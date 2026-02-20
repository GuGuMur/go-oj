package sandbox

import (
	"log"
	"sync"
	"time"
)

type SubmissionJob struct {
	ID         uint   `json:"id"`
	QuestionID uint   `json:"questionId"`
	UserID     uint   `json:"userId"`
	Code       string `json:"code"`
	Language   string `json:"language"`
	JudgeCase  string `json:"judgeCase"`
	CreatedAt  time.Time
}

type JudgeQueue struct {
	queue chan *SubmissionJob
	mu    sync.RWMutex
}

var (
	globalQueue *JudgeQueue
	once        sync.Once
)

func GetQueue() *JudgeQueue {
	once.Do(func() {
		globalQueue = &JudgeQueue{
			queue: make(chan *SubmissionJob, 1000),
		}
	})
	return globalQueue
}

func (jq *JudgeQueue) Push(job *SubmissionJob) error {
	select {
	case jq.queue <- job:
		log.Printf("Task %d added to queue for question %d\n", job.ID, job.QuestionID)
		return nil
	case <-time.After(5 * time.Second):
		log.Printf("Failed to add task %d: queue full or timeout\n", job.ID)
		return ErrQueueFull
	}
}

func (jq *JudgeQueue) Pop() *SubmissionJob {
	return <-jq.queue
}

func (jq *JudgeQueue) TryPop() (*SubmissionJob, bool) {
	select {
	case job := <-jq.queue:
		return job, true
	default:
		return nil, false
	}
}

func (jq *JudgeQueue) Size() int {
	return len(jq.queue)
}
