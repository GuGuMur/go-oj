package handlers

import (
	"encoding/json"
	"strings"
	"time"

	"backend/internal/middleware"
	"backend/internal/models"
	"backend/internal/utils"

	"github.com/gin-gonic/gin"
)

type judgeCase struct {
	Input  string `json:"input"`
	Output string `json:"output"`
}

type judgeConfig struct {
	TimeLimit   int `json:"timeLimit"`
	MemoryLimit int `json:"memoryLimit"`
	StackLimit  int `json:"stackLimit"`
}

type questionAddRequest struct {
	Title       string      `json:"title"`
	Content     string      `json:"content"`
	Tags        []string    `json:"tags"`
	Answer      string      `json:"answer"`
	JudgeCase   []judgeCase `json:"judgeCase"`
	JudgeConfig judgeConfig `json:"judgeConfig"`
}

type questionEditRequest struct {
	ID          uint        `json:"id"`
	Title       string      `json:"title"`
	Content     string      `json:"content"`
	Tags        []string    `json:"tags"`
	Answer      string      `json:"answer"`
	JudgeCase   []judgeCase `json:"judgeCase"`
	JudgeConfig judgeConfig `json:"judgeConfig"`
}

type questionUpdateRequest = questionEditRequest

type questionQueryRequest struct {
	utils.PageRequest
	UserID     uint   `json:"userId"`
	SearchText string `json:"searchText"`
	Title      string `json:"title"`
	Content    string `json:"content"`
}

type questionVO struct {
	ID          uint        `json:"id"`
	Title       string      `json:"title"`
	Content     string      `json:"content"`
	Tags        []string    `json:"tags"`
	SubmitNum   int         `json:"submitNum"`
	AcceptedNum int         `json:"acceptedNum"`
	JudgeConfig judgeConfig `json:"judgeConfig"`
	ThumbNum    int         `json:"thumbNum"`
	FavourNum   int         `json:"favourNum"`
	UserID      uint        `json:"userId"`
	CreateTime  time.Time   `json:"createTime"`
}

// QuestionAdd 添加题目
// @Summary      添加题目
// @Description  创建新的编程题目
// @Tags         question
// @Accept       json
// @Produce      json
// @Param        request  body      questionAddRequest  true  "题目信息"
// @Success      200      {object}  handlers.UserIDResponse
// @Failure      400      {object}  utils.Response
// @Router       /question/add [post]
func (h *Handler) QuestionAdd(c *gin.Context) {
	var req questionAddRequest
	if err := c.ShouldBindJSON(&req); err != nil || strings.TrimSpace(req.Title) == "" {
		status, payload := utils.Error("参数错误", utils.CodeParamsError)
		c.JSON(status, payload)
		return
	}
	user := middleware.GetLoginUser(c)
	tagsJSON, _ := json.Marshal(req.Tags)
	judgeCaseJSON, _ := json.Marshal(req.JudgeCase)
	judgeConfigJSON, _ := json.Marshal(req.JudgeConfig)
	question := models.Question{
		Title:       req.Title,
		Content:     req.Content,
		Tags:        string(tagsJSON),
		Answer:      req.Answer,
		SubmitNum:   0,
		AcceptedNum: 0,
		JudgeCase:   string(judgeCaseJSON),
		JudgeConfig: string(judgeConfigJSON),
		ThumbNum:    0,
		FavourNum:   0,
		UserID:      user.ID,
	}
	if err := h.db.Create(&question).Error; err != nil {
		status, payload := utils.Error("创建失败", utils.CodeOperationFail)
		c.JSON(status, payload)
		return
	}
	status, payload := utils.Success(question.ID)
	c.JSON(status, payload)
}

// QuestionDelete 删除题目
// @Summary      删除题目
// @Description  删除指定题目
// @Tags         question
// @Accept       json
// @Produce      json
// @Param        request  body      handlers.IDRequest  true  "题目ID"
// @Success      200      {object}  handlers.BoolResponse
// @Failure      400      {object}  utils.Response
// @Failure      403      {object}  utils.Response
// @Router       /question/delete [post]
func (h *Handler) QuestionDelete(c *gin.Context) {
	var req struct {
		ID uint `json:"id"`
	}
	if err := c.ShouldBindJSON(&req); err != nil || req.ID == 0 {
		status, payload := utils.Error("参数错误", utils.CodeParamsError)
		c.JSON(status, payload)
		return
	}
	user := middleware.GetLoginUser(c)
	var question models.Question
	if err := h.db.First(&question, req.ID).Error; err != nil {
		status, payload := utils.Error("未找到", utils.CodeNotFound)
		c.JSON(status, payload)
		return
	}
	if question.UserID != user.ID && user.UserRole != "admin" {
		status, payload := utils.Error("无权限", utils.CodeForbidden)
		c.JSON(status, payload)
		return
	}
	if err := h.db.Delete(&models.Question{}, req.ID).Error; err != nil {
		status, payload := utils.Error("删除失败", utils.CodeOperationFail)
		c.JSON(status, payload)
		return
	}
	status, payload := utils.Success(true)
	c.JSON(status, payload)
}

// QuestionUpdate 更新题目
// @Summary      更新题目
// @Description  更新题目信息
// @Tags         question
// @Accept       json
// @Produce      json
// @Param        request  body      questionUpdateRequest  true  "题目更新信息"
// @Success      200      {object}  handlers.BoolResponse
// @Failure      400      {object}  utils.Response
// @Router       /question/update [post]
func (h *Handler) QuestionUpdate(c *gin.Context) {
	var req questionUpdateRequest
	if err := c.ShouldBindJSON(&req); err != nil || req.ID == 0 {
		status, payload := utils.Error("参数错误", utils.CodeParamsError)
		c.JSON(status, payload)
		return
	}
	tagsJSON, _ := json.Marshal(req.Tags)
	judgeCaseJSON, _ := json.Marshal(req.JudgeCase)
	judgeConfigJSON, _ := json.Marshal(req.JudgeConfig)
	updates := map[string]any{}
	if req.Title != "" {
		updates["title"] = req.Title
	}
	if req.Content != "" {
		updates["content"] = req.Content
	}
	if req.Tags != nil {
		updates["tags"] = string(tagsJSON)
	}
	if req.Answer != "" {
		updates["answer"] = req.Answer
	}
	if req.JudgeCase != nil {
		updates["judge_case"] = string(judgeCaseJSON)
	}
	updates["judge_config"] = string(judgeConfigJSON)
	if err := h.db.Model(&models.Question{}).Where("id = ?", req.ID).Updates(updates).Error; err != nil {
		status, payload := utils.Error("更新失败", utils.CodeOperationFail)
		c.JSON(status, payload)
		return
	}
	status, payload := utils.Success(true)
	c.JSON(status, payload)
}

// QuestionEdit 编辑题目
// @Summary      编辑题目
// @Description  编辑用户创建的题目
// @Tags         question
// @Accept       json
// @Produce      json
// @Param        request  body      questionEditRequest  true  "题目编辑信息"
// @Success      200      {object}  handlers.BoolResponse
// @Failure      400      {object}  utils.Response
// @Failure      403      {object}  utils.Response
// @Router       /question/edit [post]
func (h *Handler) QuestionEdit(c *gin.Context) {
	var req questionEditRequest
	if err := c.ShouldBindJSON(&req); err != nil || req.ID == 0 {
		status, payload := utils.Error("参数错误", utils.CodeParamsError)
		c.JSON(status, payload)
		return
	}
	user := middleware.GetLoginUser(c)
	var question models.Question
	if err := h.db.First(&question, req.ID).Error; err != nil {
		status, payload := utils.Error("未找到", utils.CodeNotFound)
		c.JSON(status, payload)
		return
	}
	if question.UserID != user.ID && user.UserRole != "admin" {
		status, payload := utils.Error("无权限", utils.CodeForbidden)
		c.JSON(status, payload)
		return
	}
	tagsJSON, _ := json.Marshal(req.Tags)
	judgeCaseJSON, _ := json.Marshal(req.JudgeCase)
	judgeConfigJSON, _ := json.Marshal(req.JudgeConfig)
	updates := map[string]any{}
	if req.Title != "" {
		updates["title"] = req.Title
	}
	if req.Content != "" {
		updates["content"] = req.Content
	}
	if req.Tags != nil {
		updates["tags"] = string(tagsJSON)
	}
	if req.Answer != "" {
		updates["answer"] = req.Answer
	}
	if req.JudgeCase != nil {
		updates["judge_case"] = string(judgeCaseJSON)
	}
	updates["judge_config"] = string(judgeConfigJSON)
	if err := h.db.Model(&models.Question{}).Where("id = ?", req.ID).Updates(updates).Error; err != nil {
		status, payload := utils.Error("更新失败", utils.CodeOperationFail)
		c.JSON(status, payload)
		return
	}
	status, payload := utils.Success(true)
	c.JSON(status, payload)
}

// QuestionGet 获取题目
// @Summary      获取题目详情
// @Description  获取题目完整信息（包括代码和配置）
// @Tags         question
// @Accept       json
// @Produce      json
// @Param        id  query    uint  true  "题目ID"
// @Success      200  {object}  handlers.QuestionModelResponse
// @Failure      403  {object}  utils.Response
// @Failure      404  {object}  utils.Response
// @Router       /question/get [get]
func (h *Handler) QuestionGet(c *gin.Context) {
	id := c.Query("id")
	var question models.Question
	if err := h.db.First(&question, id).Error; err != nil {
		status, payload := utils.Error("未找到", utils.CodeNotFound)
		c.JSON(status, payload)
		return
	}
	user := middleware.GetLoginUser(c)
	if question.UserID != user.ID && user.UserRole != "admin" {
		status, payload := utils.Error("无权限", utils.CodeForbidden)
		c.JSON(status, payload)
		return
	}
	status, payload := utils.Success(question)
	c.JSON(status, payload)
}

// QuestionGetVO 获取题目公开信息
// @Summary      获取题目（公开信息）
// @Description  获取题目信息（不包括代码和详细答案）
// @Tags         question
// @Accept       json
// @Produce      json
// @Param        id  query    uint  true  "题目ID"
// @Success      200  {object}  handlers.QuestionVOResponse
// @Failure      404  {object}  utils.Response
// @Router       /question/get/vo [get]
func (h *Handler) QuestionGetVO(c *gin.Context) {
	id := c.Query("id")
	var question models.Question
	if err := h.db.First(&question, id).Error; err != nil {
		status, payload := utils.Error("未找到", utils.CodeNotFound)
		c.JSON(status, payload)
		return
	}
	vo := buildQuestionVO(question)
	status, payload := utils.Success(vo)
	c.JSON(status, payload)
}

// QuestionListPageVO 分页获取题目列表
// @Summary      获取题目列表
// @Description  分页获取题目列表（公开信息）
// @Tags         question
// @Accept       json
// @Produce      json
// @Param        request  body      questionQueryRequest  true  "查询条件"
// @Success      200      {object}  handlers.QuestionVOListPageResponse
// @Router       /question/list/page/vo [post]
func (h *Handler) QuestionListPageVO(c *gin.Context) {
	var req questionQueryRequest
	_ = c.ShouldBindJSON(&req)
	current, size := utils.NormalizePage(req.Current, req.PageSize)
	query := h.db.Model(&models.Question{})
	if req.Title != "" {
		query = query.Where("title LIKE ?", "%"+req.Title+"%")
	}
	if req.Content != "" {
		query = query.Where("content LIKE ?", "%"+req.Content+"%")
	}
	if req.SearchText != "" {
		query = query.Where("title LIKE ? OR content LIKE ?", "%"+req.SearchText+"%", "%"+req.SearchText+"%")
	}
	if req.UserID != 0 {
		query = query.Where("user_id = ?", req.UserID)
	}
	var total int64
	query.Count(&total)
	var questions []models.Question
	query.Order("id desc").Limit(size).Offset((current - 1) * size).Find(&questions)
	vos := make([]questionVO, 0, len(questions))
	for _, q := range questions {
		vos = append(vos, buildQuestionVO(q))
	}
	result := utils.PageResult[questionVO]{
		Records:  vos,
		Total:    total,
		Current:  current,
		PageSize: size,
	}
	status, payload := utils.Success(result)
	c.JSON(status, payload)
}

// QuestionListMyPageVO 分页获取当前用户题目列表
// @Summary      获取我的题目列表
// @Description  分页获取当前用户创建的题目列表
// @Tags         question
// @Accept       json
// @Produce      json
// @Param        request  body      questionQueryRequest  true  "查询条件"
// @Success      200      {object}  handlers.QuestionVOListPageResponse
// @Router       /question/list/my/page/vo [post]
func (h *Handler) QuestionListMyPageVO(c *gin.Context) {
	var req questionQueryRequest
	_ = c.ShouldBindJSON(&req)
	user := middleware.GetLoginUser(c)
	req.UserID = user.ID
	current, size := utils.NormalizePage(req.Current, req.PageSize)
	query := h.db.Model(&models.Question{}).Where("user_id = ?", req.UserID)
	if req.Title != "" {
		query = query.Where("title LIKE ?", "%"+req.Title+"%")
	}
	if req.Content != "" {
		query = query.Where("content LIKE ?", "%"+req.Content+"%")
	}
	if req.SearchText != "" {
		query = query.Where("title LIKE ? OR content LIKE ?", "%"+req.SearchText+"%", "%"+req.SearchText+"%")
	}
	var total int64
	query.Count(&total)
	var questions []models.Question
	query.Order("id desc").Limit(size).Offset((current - 1) * size).Find(&questions)
	vos := make([]questionVO, 0, len(questions))
	for _, q := range questions {
		vos = append(vos, buildQuestionVO(q))
	}
	result := utils.PageResult[questionVO]{
		Records:  vos,
		Total:    total,
		Current:  current,
		PageSize: size,
	}
	status, payload := utils.Success(result)
	c.JSON(status, payload)
}

// QuestionListPage 分页获取题目列表（完整信息）
// @Summary      获取题目列表（完整）
// @Description  分页获取题目列表（包含所有信息）
// @Tags         question
// @Accept       json
// @Produce      json
// @Param        request  body      questionQueryRequest  true  "查询条件"
// @Success      200      {object}  handlers.QuestionListPageResponse
// @Router       /question/list/page [post]
func (h *Handler) QuestionListPage(c *gin.Context) {
	var req questionQueryRequest
	_ = c.ShouldBindJSON(&req)
	current, size := utils.NormalizePage(req.Current, req.PageSize)
	query := h.db.Model(&models.Question{})
	var total int64
	query.Count(&total)
	var questions []models.Question
	query.Order("id desc").Limit(size).Offset((current - 1) * size).Find(&questions)
	result := utils.PageResult[models.Question]{
		Records:  questions,
		Total:    total,
		Current:  current,
		PageSize: size,
	}
	status, payload := utils.Success(result)
	c.JSON(status, payload)
}

func buildQuestionVO(question models.Question) questionVO {
	var tags []string
	_ = json.Unmarshal([]byte(question.Tags), &tags)
	var config judgeConfig
	_ = json.Unmarshal([]byte(question.JudgeConfig), &config)
	return questionVO{
		ID:          question.ID,
		Title:       question.Title,
		Content:     question.Content,
		Tags:        tags,
		SubmitNum:   question.SubmitNum,
		AcceptedNum: question.AcceptedNum,
		JudgeConfig: config,
		ThumbNum:    question.ThumbNum,
		FavourNum:   question.FavourNum,
		UserID:      question.UserID,
		CreateTime:  question.CreatedAt,
	}
}
