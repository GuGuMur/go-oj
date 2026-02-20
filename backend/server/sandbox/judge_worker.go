package sandbox

import (
	"encoding/json"
	"log"
	"sync"
	"time"

	"backend/server/models"

	"gorm.io/gorm"
)

type JudgeWorker struct {
	db    *gorm.DB
	queue *JudgeQueue
	stop  chan bool
	wg    sync.WaitGroup
}

func NewJudgeWorker(database *gorm.DB) *JudgeWorker {
	return &JudgeWorker{
		db:    database,
		queue: GetQueue(),
		stop:  make(chan bool),
	}
}

func (w *JudgeWorker) Start(workerCount int) {
	for i := 0; i < workerCount; i++ {
		w.wg.Add(1)
		go w.worker(i)
	}
	log.Printf("Started %d judge workers\n", workerCount)
}

func (w *JudgeWorker) Stop() {
	close(w.stop)
	w.wg.Wait()
	log.Println("All judge workers stopped")
}

func (w *JudgeWorker) worker(id int) {
	defer w.wg.Done()

	for {
		select {
		case <-w.stop:
			log.Printf("Worker %d stopping\n", id)
			return

		default:
			job, ok := w.queue.TryPop()
			if !ok {
				time.Sleep(100 * time.Millisecond)
				continue
			}

			log.Printf("Worker %d processing job %d\n", id, job.ID)
			result := w.judgeSubmission(job)

			if err := w.updateSubmissionStatus(job.ID, result); err != nil {
				log.Printf("Failed to update submission %d: %v\n", job.ID, err)
			}
		}
	}
}

func (w *JudgeWorker) judgeSubmission(job *SubmissionJob) *JudgeResult {
	log.Printf("Starting judge for submission %d, question %d, language %s\n", job.ID, job.QuestionID, job.Language)

	result := &JudgeResult{
		SubmitID: job.ID,
		Status:   0,
		Message:  "Wrong Answer",
	}

	var question models.Question
	if err := w.db.First(&question, job.QuestionID).Error; err != nil {
		log.Printf("Failed to get question %d: %v\n", job.QuestionID, err)
		result.Message = "Question not found"
		return result
	}
	log.Printf("Question %d found: %s\n", job.QuestionID, question.Title)

	var judgeCase []map[string]interface{}
	if err := json.Unmarshal([]byte(job.JudgeCase), &judgeCase); err != nil {
		log.Printf("Failed to parse judge case: %v\n", err)
		result.Message = "Invalid judge case format"
		return result
	}
	log.Printf("Parsed %d test cases\n", len(judgeCase))

	inputs := make([]string, 0)
	for _, tc := range judgeCase {
		if input, ok := tc["input"].(string); ok {
			inputs = append(inputs, input)
		}
	}
	log.Printf("Extracted %d inputs from test cases\n", len(inputs))

	log.Printf("Executing code with language %s\n", job.Language)
	execResult := ExecuteLanguageCode(job.Code, job.Language, inputs)
	log.Printf("Execution completed - Status: %d, Message: %s\n", execResult.Status, execResult.Message)

	if execResult.Status != 1 {
		// execResult.Status: 1=Success, 2=Error, 3=Compile/Runtime Error
		// result.Status: 0=Wrong Answer, 1=Accepted, 2=Error, 3=Compile Error
		result.Status = execResult.Status - 1 // 2->1(Error), 3->2(Compile Error)
		result.Message = execResult.Message
		result.TestOutput = execResult.OutputList
		result.JudgeInfo = execResult.JudgeInfo
		log.Printf("Execution failed: status=%d, message=%s\n", result.Status, execResult.Message)
		return result
	}

	log.Printf("Comparing outputs: got %d outputs, expected %d test cases\n", len(execResult.OutputList), len(judgeCase))
	passed := true
	for i, expected := range judgeCase {
		if i >= len(execResult.OutputList) {
			log.Printf("Test case %d: missing output\n", i)
			passed = false
			break
		}

		expectedOutput := expected["output"].(string)
		actualOutput := execResult.OutputList[i]
		if !CheckAnswer(actualOutput, expectedOutput) {
			log.Printf("Test case %d failed: expected '%s', got '%s'\n", i, expectedOutput, actualOutput)
			passed = false
			break
		} else {
			log.Printf("Test case %d passed\n", i)
		}
	}

	if passed {
		result.Status = 1
		result.Message = "Accepted"
		log.Printf("All test cases passed!\n")
		// 更新题目的通过数
		w.db.Model(&question).Update("accepted_num", gorm.Expr("accepted_num + 1"))
	} else {
		log.Printf("Some test cases failed\n")
	}

	result.TestOutput = execResult.OutputList
	result.JudgeInfo = execResult.JudgeInfo

	return result
}

func (w *JudgeWorker) updateSubmissionStatus(submitID uint, result *JudgeResult) error {
	log.Printf("Updating submission %d status: %d (%s)\n", submitID, result.Status, result.Message)

	judgeInfoJSON, err := json.Marshal(result.JudgeInfo)
	if err != nil {
		log.Printf("Failed to marshal judge info: %v\n", err)
		return err
	}

	// 状态值：
	// 0: Waiting
	// 1: Judging
	// 2: Accepted
	// 3: Wrong Answer
	// 4: Compile Error
	// 5: Runtime Error
	//
	// result.Status：
	// 0: Wrong Answer
	// 1: Accepted
	// 2: Compile/Runtime Error
	//
	// 映射到正确的数据库状态
	var dbStatus int
	switch result.Status {
	case 1: // Accepted
		dbStatus = 2
	case 2: // Compile/Runtime Error
		dbStatus = 4
	default: // 0: Wrong Answer
		dbStatus = 3
	}

	update := map[string]interface{}{
		"status":     dbStatus,
		"judge_info": string(judgeInfoJSON),
		"updated_at": time.Now(),
	}

	err = w.db.Model(&models.QuestionSubmit{}).Where("id = ?", submitID).Updates(update).Error
	if err != nil {
		log.Printf("Failed to update submission %d in database: %v\n", submitID, err)
	} else {
		log.Printf("Successfully updated submission %d in database with status %d\n", submitID, dbStatus)
	}
	return err
}
