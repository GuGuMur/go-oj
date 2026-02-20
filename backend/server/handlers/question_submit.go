package handlers

import (
	"fmt"
	"time"

	"backend/server/middleware"
	"backend/server/models"
	"backend/server/sandbox"
	"backend/server/utils"

	"github.com/gin-gonic/gin"
	"gorm.io/gorm"
)

type questionSubmitAddRequest struct {
	QuestionID uint   `json:"questionId"`
	Language   string `json:"language"`
	Code       string `json:"code"`
}

type questionSubmitQueryRequest struct {
	utils.PageRequest
	QuestionID uint `json:"questionId"`
	UserID     uint `json:"userId"`
}

type questionSubmitVO struct {
	ID         uint      `json:"id"`
	Language   string    `json:"language"`
	Status     int       `json:"status"`
	QuestionID uint      `json:"questionId"`
	UserID     uint      `json:"userId"`
	CreateTime time.Time `json:"createTime"`
}

type SupportedLanguageResponse struct {
	Code    int               `json:"code"`
	Data    map[string]string `json:"data"`
	Message string            `json:"message"`
}

// QuestionSubmitDo 提交题目代码
// @Summary      提交题目
// @Description  提交编程题目的代码
// @Tags         questionSubmit
// @Accept       json
// @Produce      json
// @Param        request  body      questionSubmitAddRequest  true  "提交信息"
// @Success      200      {object}  handlers.UserIDResponse
// @Failure      400      {object}  utils.Response
// @Failure      404      {object}  utils.Response
// @Router       /question/submit/do [post]
func (h *Handler) QuestionSubmitDo(c *gin.Context) {
	var req questionSubmitAddRequest
	if err := c.ShouldBindJSON(&req); err != nil || req.QuestionID == 0 {
		status, payload := utils.Error("参数错误", utils.CodeParamsError)
		c.JSON(status, payload)
		return
	}
	user := middleware.GetLoginUser(c)
	var question models.Question
	if err := h.db.First(&question, req.QuestionID).Error; err != nil {
		status, payload := utils.Error("题目不存在", utils.CodeNotFound)
		c.JSON(status, payload)
		return
	}
	submit := models.QuestionSubmit{
		QuestionID: req.QuestionID,
		UserID:     user.ID,
		Language:   req.Language,
		Code:       req.Code,
		Status:     0, // Waiting
		JudgeInfo:  "{}",
	}
	if err := h.db.Create(&submit).Error; err != nil {
		status, payload := utils.Error("提交失败", utils.CodeOperationFail)
		c.JSON(status, payload)
		return
	}
	_ = h.db.Model(&question).Update("submit_num", gorm.Expr("submit_num + 1"))

	// 将提交加入判题队列
	job := &sandbox.SubmissionJob{
		ID:         submit.ID,
		QuestionID: req.QuestionID,
		UserID:     user.ID,
		Code:       req.Code,
		Language:   req.Language,
		JudgeCase:  question.JudgeCase,
		CreatedAt:  time.Now(),
	}

	queue := sandbox.GetQueue()
	if err := queue.Push(job); err != nil {
		// 队列满或其他错误，记录日志但不返回错误给用户
		fmt.Println("Failed to push job to queue:", err)
	}

	status, payload := utils.Success(submit.ID)
	c.JSON(status, payload)
}

// QuestionSubmitListPage 分页获取题目提交记录
// @Summary      获取提交记录列表
// @Description  分页获取题目提交记录
// @Tags         questionSubmit
// @Accept       json
// @Produce      json
// @Param        request  body      questionSubmitQueryRequest  true  "查询条件"
// @Success      200      {object}  handlers.QuestionSubmitVOListPageResponse
// @Router       /question/submit/list/page [post]
func (h *Handler) QuestionSubmitListPage(c *gin.Context) {
	var req questionSubmitQueryRequest
	_ = c.ShouldBindJSON(&req)
	current, size := utils.NormalizePage(req.Current, req.PageSize)
	query := h.db.Model(&models.QuestionSubmit{})
	if req.QuestionID != 0 {
		query = query.Where("question_id = ?", req.QuestionID)
	}
	if req.UserID != 0 {
		query = query.Where("user_id = ?", req.UserID)
	}
	var total int64
	query.Count(&total)
	var submits []models.QuestionSubmit
	query.Order("id desc").Limit(size).Offset((current - 1) * size).Find(&submits)
	vos := make([]questionSubmitVO, 0, len(submits))
	for _, s := range submits {
		vos = append(vos, questionSubmitVO{
			ID:         s.ID,
			Language:   s.Language,
			Status:     s.Status,
			QuestionID: s.QuestionID,
			UserID:     s.UserID,
			CreateTime: s.CreatedAt,
		})
	}
	result := utils.PageResult[questionSubmitVO]{
		Records:  vos,
		Total:    total,
		Current:  current,
		PageSize: size,
	}
	status, payload := utils.Success(result)
	c.JSON(status, payload)
}

// QuestionSubmitGet 获取单个提交的详细信息
// @Summary      获取提交详情
// @Description  获取单个提交的详细判题信息
// @Tags         questionSubmit
// @Accept       json
// @Produce      json
// @Param        id   query    uint  true  "提交ID"
// @Success      200  {object}  questionSubmitVO
// @Failure      404  {object}  utils.Response
// @Router       /question/submit/get [get]
func (h *Handler) QuestionSubmitGet(c *gin.Context) {
	submitID := c.Query("id")
	if submitID == "" {
		status, payload := utils.Error("参数错误", utils.CodeParamsError)
		c.JSON(status, payload)
		return
	}

	var submit models.QuestionSubmit
	if err := h.db.First(&submit, submitID).Error; err != nil {
		status, payload := utils.Error("提交不存在", utils.CodeNotFound)
		c.JSON(status, payload)
		return
	}

	vo := questionSubmitVO{
		ID:         submit.ID,
		Language:   submit.Language,
		Status:     submit.Status,
		QuestionID: submit.QuestionID,
		UserID:     submit.UserID,
		CreateTime: submit.CreatedAt,
	}

	status, payload := utils.Success(vo)
	c.JSON(status, payload)
}

// SupportedLanguages 获取支持的编程语言列表
// @Summary      获取支持的编程语言
// @Description  获取支持的编程语言列表
// @Tags         questionSubmit
// @Accept       json
// @Produce      json
// @Success      200  {object}  handlers.SupportedLanguageResponse
// @Router       /question/submit/supported-languages [get]
func (h *Handler) SupportedLanguages(c *gin.Context) {
	languages := map[string]string{
		"c":          "C",
		"cpp":        "C++",
		"go":         "Go",
		"python":     "Python",
		"java":       "Java",
		"javascript": "JavaScript",
	}
	status, payload := utils.Success(languages)
	c.JSON(status, payload)
}
