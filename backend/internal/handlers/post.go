package handlers

import (
	"encoding/json"
	"strings"
	"time"

	"backend/internal/middleware"
	"backend/internal/models"
	"backend/internal/utils"

	"github.com/gin-gonic/gin"
	"gorm.io/gorm"
)

type postAddRequest struct {
	Title   string   `json:"title"`
	Content string   `json:"content"`
	Tags    []string `json:"tags"`
}

type postEditRequest struct {
	ID      uint     `json:"id"`
	Title   string   `json:"title"`
	Content string   `json:"content"`
	Tags    []string `json:"tags"`
}

type postUpdateRequest struct {
	ID      uint     `json:"id"`
	Title   string   `json:"title"`
	Content string   `json:"content"`
	Tags    []string `json:"tags"`
}

type postQueryRequest struct {
	utils.PageRequest
	UserID     uint   `json:"userId"`
	SearchText string `json:"searchText"`
	Title      string `json:"title"`
	Content    string `json:"content"`
}

type postVO struct {
	ID         uint      `json:"id"`
	Title      string    `json:"title"`
	Content    string    `json:"content"`
	Tags       []string  `json:"tags"`
	ThumbNum   int       `json:"thumbNum"`
	FavourNum  int       `json:"favourNum"`
	UserID     uint      `json:"userId"`
	CreateTime time.Time `json:"createTime"`
}

// PostAdd 添加帖子
// @Summary      添加帖子
// @Description  创建新的帖子
// @Tags         post
// @Accept       json
// @Produce      json
// @Param        request  body      postAddRequest  true  "帖子信息"
// @Success      200      {object}  handlers.UserIDResponse
// @Failure      400      {object}  utils.Response
// @Router       /post/add [post]
func (h *Handler) PostAdd(c *gin.Context) {
	var req postAddRequest
	if err := c.ShouldBindJSON(&req); err != nil || strings.TrimSpace(req.Title) == "" {
		status, payload := utils.Error("参数错误", utils.CodeParamsError)
		c.JSON(status, payload)
		return
	}
	user := middleware.GetLoginUser(c)
	tagsJSON, _ := json.Marshal(req.Tags)
	post := models.Post{
		Title:     req.Title,
		Content:   req.Content,
		Tags:      string(tagsJSON),
		ThumbNum:  0,
		FavourNum: 0,
		UserID:    user.ID,
	}
	if err := h.db.Create(&post).Error; err != nil {
		status, payload := utils.Error("创建失败", utils.CodeOperationFail)
		c.JSON(status, payload)
		return
	}
	status, payload := utils.Success(post.ID)
	c.JSON(status, payload)
}

// PostDelete 删除帖子
// @Summary      删除帖子
// @Description  删除指定帖子
// @Tags         post
// @Accept       json
// @Produce      json
// @Param        request  body      handlers.IDRequest  true  "帖子ID"
// @Success      200      {object}  handlers.BoolResponse
// @Failure      400      {object}  utils.Response
// @Failure      403      {object}  utils.Response
// @Router       /post/delete [post]
func (h *Handler) PostDelete(c *gin.Context) {
	var req struct {
		ID uint `json:"id"`
	}
	if err := c.ShouldBindJSON(&req); err != nil || req.ID == 0 {
		status, payload := utils.Error("参数错误", utils.CodeParamsError)
		c.JSON(status, payload)
		return
	}
	user := middleware.GetLoginUser(c)
	var post models.Post
	if err := h.db.First(&post, req.ID).Error; err != nil {
		status, payload := utils.Error("未找到", utils.CodeNotFound)
		c.JSON(status, payload)
		return
	}
	if post.UserID != user.ID && user.UserRole != "admin" {
		status, payload := utils.Error("无权限", utils.CodeForbidden)
		c.JSON(status, payload)
		return
	}
	if err := h.db.Delete(&models.Post{}, req.ID).Error; err != nil {
		status, payload := utils.Error("删除失败", utils.CodeOperationFail)
		c.JSON(status, payload)
		return
	}
	status, payload := utils.Success(true)
	c.JSON(status, payload)
}

// PostUpdate 更新帖子
// @Summary      更新帖子
// @Description  更新帖子信息
// @Tags         post
// @Accept       json
// @Produce      json
// @Param        request  body      postUpdateRequest  true  "帖子更新信息"
// @Success      200      {object}  handlers.BoolResponse
// @Failure      400      {object}  utils.Response
// @Router       /post/update [post]
func (h *Handler) PostUpdate(c *gin.Context) {
	var req postUpdateRequest
	if err := c.ShouldBindJSON(&req); err != nil || req.ID == 0 {
		status, payload := utils.Error("参数错误", utils.CodeParamsError)
		c.JSON(status, payload)
		return
	}
	tagsJSON, _ := json.Marshal(req.Tags)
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
	if err := h.db.Model(&models.Post{}).Where("id = ?", req.ID).Updates(updates).Error; err != nil {
		status, payload := utils.Error("更新失败", utils.CodeOperationFail)
		c.JSON(status, payload)
		return
	}
	status, payload := utils.Success(true)
	c.JSON(status, payload)
}

// PostEdit 编辑帖子
// @Summary      编辑帖子
// @Description  编辑用户创建的帖子
// @Tags         post
// @Accept       json
// @Produce      json
// @Param        request  body      postEditRequest  true  "帖子编辑信息"
// @Success      200      {object}  handlers.BoolResponse
// @Failure      400      {object}  utils.Response
// @Failure      403      {object}  utils.Response
// @Router       /post/edit [post]
func (h *Handler) PostEdit(c *gin.Context) {
	var req postEditRequest
	if err := c.ShouldBindJSON(&req); err != nil || req.ID == 0 {
		status, payload := utils.Error("参数错误", utils.CodeParamsError)
		c.JSON(status, payload)
		return
	}
	user := middleware.GetLoginUser(c)
	var post models.Post
	if err := h.db.First(&post, req.ID).Error; err != nil {
		status, payload := utils.Error("未找到", utils.CodeNotFound)
		c.JSON(status, payload)
		return
	}
	if post.UserID != user.ID && user.UserRole != "admin" {
		status, payload := utils.Error("无权限", utils.CodeForbidden)
		c.JSON(status, payload)
		return
	}
	tagsJSON, _ := json.Marshal(req.Tags)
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
	if err := h.db.Model(&models.Post{}).Where("id = ?", req.ID).Updates(updates).Error; err != nil {
		status, payload := utils.Error("更新失败", utils.CodeOperationFail)
		c.JSON(status, payload)
		return
	}
	status, payload := utils.Success(true)
	c.JSON(status, payload)
}

// PostGetVO 获取帖子公开信息
// @Summary      获取帖子详情
// @Description  获取帖子信息（公开展示）
// @Tags         post
// @Accept       json
// @Produce      json
// @Param        id  query    uint  true  "帖子ID"
// @Success      200  {object}  handlers.PostVOResponse
// @Failure      404  {object}  utils.Response
// @Router       /post/get/vo [get]
func (h *Handler) PostGetVO(c *gin.Context) {
	id := c.Query("id")
	var post models.Post
	if err := h.db.First(&post, id).Error; err != nil {
		status, payload := utils.Error("未找到", utils.CodeNotFound)
		c.JSON(status, payload)
		return
	}
	vo := buildPostVO(post)
	status, payload := utils.Success(vo)
	c.JSON(status, payload)
}

// PostListPageVO 分页获取帖子列表
// @Summary      获取帖子列表
// @Description  分页获取帖子列表（支持搜索和过滤）
// @Tags         post
// @Accept       json
// @Produce      json
// @Param        request  body      postQueryRequest  true  "查询条件"
// @Success      200      {object}  handlers.PostVOListPageResponse
// @Router       /post/list/page/vo [post]
func (h *Handler) PostListPageVO(c *gin.Context) {
	var req postQueryRequest
	_ = c.ShouldBindJSON(&req)
	current, size := utils.NormalizePage(req.Current, req.PageSize)
	query := h.db.Model(&models.Post{})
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
	var posts []models.Post
	query.Order("id desc").Limit(size).Offset((current - 1) * size).Find(&posts)
	vos := make([]postVO, 0, len(posts))
	for _, post := range posts {
		vos = append(vos, buildPostVO(post))
	}
	result := utils.PageResult[postVO]{
		Records:  vos,
		Total:    total,
		Current:  current,
		PageSize: size,
	}
	status, payload := utils.Success(result)
	c.JSON(status, payload)
}

// PostListMyPageVO 分页获取当前用户帖子列表
// @Summary      获取我的帖子列表
// @Description  分页获取当前用户创建的帖子列表
// @Tags         post
// @Accept       json
// @Produce      json
// @Param        request  body      postQueryRequest  true  "查询条件"
// @Success      200      {object}  handlers.PostVOListPageResponse
// @Router       /post/list/my/page/vo [post]
func (h *Handler) PostListMyPageVO(c *gin.Context) {
	var req postQueryRequest
	_ = c.ShouldBindJSON(&req)
	user := middleware.GetLoginUser(c)
	req.UserID = user.ID
	current, size := utils.NormalizePage(req.Current, req.PageSize)
	query := h.db.Model(&models.Post{}).Where("user_id = ?", req.UserID)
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
	var posts []models.Post
	query.Order("id desc").Limit(size).Offset((current - 1) * size).Find(&posts)
	vos := make([]postVO, 0, len(posts))
	for _, post := range posts {
		vos = append(vos, buildPostVO(post))
	}
	result := utils.PageResult[postVO]{
		Records:  vos,
		Total:    total,
		Current:  current,
		PageSize: size,
	}
	status, payload := utils.Success(result)
	c.JSON(status, payload)
}

// PostSearchPageVO 搜索帖子
// @Summary      搜索帖子
// @Description  搜索帖子内容
// @Tags         post
// @Accept       json
// @Produce      json
// @Param        request  body      postQueryRequest  true  "搜索条件"
// @Success      200      {object}  handlers.PostVOListPageResponse
// @Router       /post/search/page/vo [post]
func (h *Handler) PostSearchPageVO(c *gin.Context) {
	h.PostListPageVO(c)
}

// PostThumbToggle 点赞/取消点赞帖子
// @Summary      切换帖子点赞
// @Description  点赞或取消点赞帖子
// @Tags         post
// @Accept       json
// @Produce      json
// @Param        request  body      handlers.PostIDRequest  true  "帖子ID"
// @Success      200      {object}  handlers.IntResponse
// @Failure      400      {object}  utils.Response
// @Router       /post/thumb/toggle [post]
func (h *Handler) PostThumbToggle(c *gin.Context) {
	var req struct {
		PostID uint `json:"postId"`
	}
	if err := c.ShouldBindJSON(&req); err != nil || req.PostID == 0 {
		status, payload := utils.Error("参数错误", utils.CodeParamsError)
		c.JSON(status, payload)
		return
	}
	user := middleware.GetLoginUser(c)
	var result int
	err := h.db.Transaction(func(tx *gorm.DB) error {
		var thumb models.PostThumb
		if err := tx.Where("post_id = ? AND user_id = ?", req.PostID, user.ID).First(&thumb).Error; err == nil {
			if err := tx.Delete(&thumb).Error; err != nil {
				return err
			}
			if err := tx.Model(&models.Post{}).Where("id = ?", req.PostID).Update("thumb_num", gorm.Expr("thumb_num - 1")).Error; err != nil {
				return err
			}
			result = -1
			return nil
		}
		if err := tx.Create(&models.PostThumb{PostID: req.PostID, UserID: user.ID}).Error; err != nil {
			return err
		}
		if err := tx.Model(&models.Post{}).Where("id = ?", req.PostID).Update("thumb_num", gorm.Expr("thumb_num + 1")).Error; err != nil {
			return err
		}
		result = 1
		return nil
	})
	if err != nil {
		status, payload := utils.Error("操作失败", utils.CodeOperationFail)
		c.JSON(status, payload)
		return
	}
	status, payload := utils.Success(result)
	c.JSON(status, payload)
}

// PostFavourToggle 收藏/取消收藏帖子
// @Summary      切换帖子收藏
// @Description  收藏或取消收藏帖子
// @Tags         post
// @Accept       json
// @Produce      json
// @Param        request  body      handlers.PostIDRequest  true  "帖子ID"
// @Success      200      {object}  handlers.IntResponse
// @Failure      400      {object}  utils.Response
// @Router       /post/favour/toggle [post]
func (h *Handler) PostFavourToggle(c *gin.Context) {
	var req struct {
		PostID uint `json:"postId"`
	}
	if err := c.ShouldBindJSON(&req); err != nil || req.PostID == 0 {
		status, payload := utils.Error("参数错误", utils.CodeParamsError)
		c.JSON(status, payload)
		return
	}
	user := middleware.GetLoginUser(c)
	var result int
	err := h.db.Transaction(func(tx *gorm.DB) error {
		var favour models.PostFavour
		if err := tx.Where("post_id = ? AND user_id = ?", req.PostID, user.ID).First(&favour).Error; err == nil {
			if err := tx.Delete(&favour).Error; err != nil {
				return err
			}
			if err := tx.Model(&models.Post{}).Where("id = ?", req.PostID).Update("favour_num", gorm.Expr("favour_num - 1")).Error; err != nil {
				return err
			}
			result = -1
			return nil
		}
		if err := tx.Create(&models.PostFavour{PostID: req.PostID, UserID: user.ID}).Error; err != nil {
			return err
		}
		if err := tx.Model(&models.Post{}).Where("id = ?", req.PostID).Update("favour_num", gorm.Expr("favour_num + 1")).Error; err != nil {
			return err
		}
		result = 1
		return nil
	})
	if err != nil {
		status, payload := utils.Error("操作失败", utils.CodeOperationFail)
		c.JSON(status, payload)
		return
	}
	status, payload := utils.Success(result)
	c.JSON(status, payload)
}

// PostFavourListMy 获取当前用户收藏的帖子列表
// @Summary      获取我的收藏
// @Description  获取当前用户收藏的帖子列表
// @Tags         post
// @Accept       json
// @Produce      json
// @Param        request  body      postQueryRequest  true  "查询条件"
// @Success      200      {object}  handlers.PostVOListPageResponse
// @Router       /post/favour/list/my [post]
func (h *Handler) PostFavourListMy(c *gin.Context) {
	var req postQueryRequest
	_ = c.ShouldBindJSON(&req)
	user := middleware.GetLoginUser(c)
	current, size := utils.NormalizePage(req.Current, req.PageSize)
	var total int64
	query := h.db.Table("post_favour").Where("user_id = ?", user.ID)
	query.Count(&total)
	var favours []models.PostFavour
	query.Order("id desc").Limit(size).Offset((current - 1) * size).Find(&favours)
	postIDs := make([]uint, 0, len(favours))
	for _, f := range favours {
		postIDs = append(postIDs, f.PostID)
	}
	var posts []models.Post
	if len(postIDs) > 0 {
		h.db.Where("id IN ?", postIDs).Find(&posts)
	}
	vos := make([]postVO, 0, len(posts))
	for _, post := range posts {
		vos = append(vos, buildPostVO(post))
	}
	result := utils.PageResult[postVO]{
		Records:  vos,
		Total:    total,
		Current:  current,
		PageSize: size,
	}
	status, payload := utils.Success(result)
	c.JSON(status, payload)
}

// PostFavourListByUser 获取指定用户收藏的帖子列表
// @Summary      获取用户收藏列表
// @Description  获取指定用户收藏的帖子列表
// @Tags         post
// @Accept       json
// @Produce      json
// @Param        request  body      handlers.UserIDAndPageRequest  true  "用户ID和分页条件"
// @Success      200      {object}  handlers.PostVOListPageResponse
// @Failure      400      {object}  utils.Response
// @Router       /post/favour/list/by/user [post]
func (h *Handler) PostFavourListByUser(c *gin.Context) {
	var req struct {
		utils.PageRequest
		UserID uint `json:"userId"`
	}
	if err := c.ShouldBindJSON(&req); err != nil || req.UserID == 0 {
		status, payload := utils.Error("参数错误", utils.CodeParamsError)
		c.JSON(status, payload)
		return
	}
	current, size := utils.NormalizePage(req.Current, req.PageSize)
	var total int64
	query := h.db.Table("post_favour").Where("user_id = ?", req.UserID)
	query.Count(&total)
	var favours []models.PostFavour
	query.Order("id desc").Limit(size).Offset((current - 1) * size).Find(&favours)
	postIDs := make([]uint, 0, len(favours))
	for _, f := range favours {
		postIDs = append(postIDs, f.PostID)
	}
	var posts []models.Post
	if len(postIDs) > 0 {
		h.db.Where("id IN ?", postIDs).Find(&posts)
	}
	vos := make([]postVO, 0, len(posts))
	for _, post := range posts {
		vos = append(vos, buildPostVO(post))
	}
	result := utils.PageResult[postVO]{
		Records:  vos,
		Total:    total,
		Current:  current,
		PageSize: size,
	}
	status, payload := utils.Success(result)
	c.JSON(status, payload)
}

func buildPostVO(post models.Post) postVO {
	var tags []string
	_ = json.Unmarshal([]byte(post.Tags), &tags)
	return postVO{
		ID:         post.ID,
		Title:      post.Title,
		Content:    post.Content,
		Tags:       tags,
		ThumbNum:   post.ThumbNum,
		FavourNum:  post.FavourNum,
		UserID:     post.UserID,
		CreateTime: post.CreatedAt,
	}
}
