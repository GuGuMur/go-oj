package handlers

import (
	"strings"

	"backend/internal/middleware"
	"backend/internal/models"
	"backend/internal/utils"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
)

type userRegisterRequest struct {
	UserAccount   string `json:"userAccount"`
	UserPassword  string `json:"userPassword"`
	CheckPassword string `json:"checkPassword"`
}

type userLoginRequest struct {
	UserAccount  string `json:"userAccount"`
	UserPassword string `json:"userPassword"`
}

type userAddRequest struct {
	UserAccount  string `json:"userAccount"`
	UserPassword string `json:"userPassword"`
	UserName     string `json:"userName"`
	UserAvatar   string `json:"userAvatar"`
	UserProfile  string `json:"userProfile"`
	UserRole     string `json:"userRole"`
}

type userUpdateRequest struct {
	ID          uint   `json:"id"`
	UserName    string `json:"userName"`
	UserAvatar  string `json:"userAvatar"`
	UserProfile string `json:"userProfile"`
	UserRole    string `json:"userRole"`
}

type userUpdateMyRequest struct {
	UserName    string `json:"userName"`
	UserAvatar  string `json:"userAvatar"`
	UserProfile string `json:"userProfile"`
}

type userQueryRequest struct {
	utils.PageRequest
	UserName    string `json:"userName"`
	UserRole    string `json:"userRole"`
	UserAccount string `json:"userAccount"`
}

type loginUserVO struct {
	ID          uint   `json:"id"`
	UserAccount string `json:"userAccount"`
	UserName    string `json:"userName"`
	UserAvatar  string `json:"userAvatar"`
	UserProfile string `json:"userProfile"`
	UserRole    string `json:"userRole"`
	Token       string `json:"token"`
}

type userVO struct {
	ID          uint   `json:"id"`
	UserAccount string `json:"userAccount"`
	UserName    string `json:"userName"`
	UserAvatar  string `json:"userAvatar"`
	UserProfile string `json:"userProfile"`
	UserRole    string `json:"userRole"`
}

// UserRegister 用户注册
// @Summary      用户注册
// @Description  用户账号密码注册
// @Tags         user
// @Accept       json
// @Produce      json
// @Param        request  body      userRegisterRequest  true  "注册请求"
// @Success      200      {object}  handlers.UserIDResponse
// @Failure      400      {object}  utils.Response
// @Router       /user/register [post]
func (h *Handler) UserRegister(c *gin.Context) {
	var req userRegisterRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		status, payload := utils.Error("参数错误", utils.CodeParamsError)
		c.JSON(status, payload)
		return
	}
	if strings.TrimSpace(req.UserAccount) == "" || strings.TrimSpace(req.UserPassword) == "" || req.UserPassword != req.CheckPassword {
		status, payload := utils.Error("参数错误", utils.CodeParamsError)
		c.JSON(status, payload)
		return
	}
	var count int64
	h.db.Model(&models.User{}).Where("user_account = ?", req.UserAccount).Count(&count)
	if count > 0 {
		status, payload := utils.Error("账号已存在", utils.CodeOperationFail)
		c.JSON(status, payload)
		return
	}
	hash, err := utils.HashPassword(req.UserPassword)
	if err != nil {
		status, payload := utils.Error("系统错误", utils.CodeSystemError)
		c.JSON(status, payload)
		return
	}
	user := models.User{
		UserAccount:  req.UserAccount,
		UserPassword: hash,
		UserRole:     "user",
	}
	if err := h.db.Create(&user).Error; err != nil {
		status, payload := utils.Error("创建失败", utils.CodeOperationFail)
		c.JSON(status, payload)
		return
	}
	status, payload := utils.Success(user.ID)
	c.JSON(status, payload)
}

// UserLogin 用户登录
// @Summary      用户登录
// @Description  用户账号密码登录
// @Tags         user
// @Accept       json
// @Produce      json
// @Param        request  body      userLoginRequest  true  "登录请求"
// @Success      200      {object}  handlers.LoginUserVOResponse
// @Failure      401      {object}  utils.Response
// @Router       /user/login [post]
func (h *Handler) UserLogin(c *gin.Context) {
	var req userLoginRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		status, payload := utils.Error("参数错误", utils.CodeParamsError)
		c.JSON(status, payload)
		return
	}
	var user models.User
	if err := h.db.Where("user_account = ?", req.UserAccount).First(&user).Error; err != nil {
		// if err := h.db.Where("user_account = ? OR user_email = ?", req.UserAccount, req.UserAccount).First(&user).Error; err != nil {
		status, payload := utils.Error("账号或密码错误", utils.CodeNoAuth)
		c.JSON(status, payload)
		return
	}
	if !utils.CheckPassword(user.UserPassword, req.UserPassword) {
		status, payload := utils.Error("账号或密码错误", utils.CodeNoAuth)
		c.JSON(status, payload)
		return
	}
	token := uuid.NewString()
	if err := h.db.Model(&user).Update("token", token).Error; err != nil {
		status, payload := utils.Error("系统错误", utils.CodeSystemError)
		c.JSON(status, payload)
		return
	}
	payload := loginUserVO{
		ID:          user.ID,
		UserAccount: user.UserAccount,
		UserName:    user.UserName,
		UserAvatar:  user.UserAvatar,
		UserProfile: user.UserProfile,
		UserRole:    user.UserRole,
		Token:       token,
	}
	status, resp := utils.Success(payload)
	c.JSON(status, resp)
}

// UserLogout 用户登出
// @Summary      用户登出
// @Description  清除用户token
// @Tags         user
// @Accept       json
// @Produce      json
// @Success      200  {object}  handlers.BoolResponse
// @Failure      401  {object}  utils.Response
// @Router       /user/logout [post]
func (h *Handler) UserLogout(c *gin.Context) {
	user := middleware.GetLoginUser(c)
	if user.ID == 0 {
		status, payload := utils.Error("未登录", utils.CodeNoAuth)
		c.JSON(status, payload)
		return
	}
	if err := h.db.Model(&models.User{}).Where("id = ?", user.ID).Update("token", "").Error; err != nil {
		status, payload := utils.Error("系统错误", utils.CodeSystemError)
		c.JSON(status, payload)
		return
	}
	status, payload := utils.Success(true)
	c.JSON(status, payload)
}

// UserGetLogin 获取当前登录用户
// @Summary      获取当前用户
// @Description  获取已登录用户的信息
// @Tags         user
// @Accept       json
// @Produce      json
// @Success      200  {object}  handlers.LoginUserVOResponse
// @Failure      401  {object}  utils.Response
// @Router       /user/get/login [get]
func (h *Handler) UserGetLogin(c *gin.Context) {
	user := middleware.GetLoginUser(c)
	payload := loginUserVO{
		ID:          user.ID,
		UserAccount: user.UserAccount,
		UserName:    user.UserName,
		UserAvatar:  user.UserAvatar,
		UserProfile: user.UserProfile,
		UserRole:    user.UserRole,
		Token:       user.Token,
	}
	status, resp := utils.Success(payload)
	c.JSON(status, resp)
}

// UserAdd 添加用户（管理员）
// @Summary      添加用户
// @Description  管理员创建新用户
// @Tags         user
// @Accept       json
// @Produce      json
// @Param        request  body      userAddRequest  true  "用户信息"
// @Success      200      {object}  handlers.UserIDResponse
// @Failure      400      {object}  utils.Response
// @Router       /user/add [post]
func (h *Handler) UserAdd(c *gin.Context) {
	var req userAddRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		status, payload := utils.Error("参数错误", utils.CodeParamsError)
		c.JSON(status, payload)
		return
	}
	if strings.TrimSpace(req.UserAccount) == "" || strings.TrimSpace(req.UserPassword) == "" {
		status, payload := utils.Error("参数错误", utils.CodeParamsError)
		c.JSON(status, payload)
		return
	}
	hash, err := utils.HashPassword(req.UserPassword)
	if err != nil {
		status, payload := utils.Error("系统错误", utils.CodeSystemError)
		c.JSON(status, payload)
		return
	}
	role := req.UserRole
	if role == "" {
		role = "user"
	}
	user := models.User{
		UserAccount:  req.UserAccount,
		UserPassword: hash,
		UserName:     req.UserName,
		UserAvatar:   req.UserAvatar,
		UserProfile:  req.UserProfile,
		UserRole:     role,
	}
	if err := h.db.Create(&user).Error; err != nil {
		status, payload := utils.Error("创建失败", utils.CodeOperationFail)
		c.JSON(status, payload)
		return
	}
	status, payload := utils.Success(user.ID)
	c.JSON(status, payload)
}

// UserDelete 删除用户（管理员）
// @Summary      删除用户
// @Description  管理员删除用户
// @Tags         user
// @Accept       json
// @Produce      json
// @Param        request  body      handlers.IDRequest  true  "用户ID"
// @Success      200      {object}  handlers.BoolResponse
// @Failure      400      {object}  utils.Response
// @Router       /user/delete [post]
func (h *Handler) UserDelete(c *gin.Context) {
	var req struct {
		ID uint `json:"id"`
	}
	if err := c.ShouldBindJSON(&req); err != nil || req.ID == 0 {
		status, payload := utils.Error("参数错误", utils.CodeParamsError)
		c.JSON(status, payload)
		return
	}
	if err := h.db.Delete(&models.User{}, req.ID).Error; err != nil {
		status, payload := utils.Error("删除失败", utils.CodeOperationFail)
		c.JSON(status, payload)
		return
	}
	status, payload := utils.Success(true)
	c.JSON(status, payload)
}

// UserUpdate 更新用户信息（管理员）
// @Summary      更新用户
// @Description  管理员更新用户信息
// @Tags         user
// @Accept       json
// @Produce      json
// @Param        request  body      userUpdateRequest  true  "用户更新信息"
// @Success      200      {object}  handlers.BoolResponse
// @Failure      400      {object}  utils.Response
// @Router       /user/update [post]
func (h *Handler) UserUpdate(c *gin.Context) {
	var req userUpdateRequest
	if err := c.ShouldBindJSON(&req); err != nil || req.ID == 0 {
		status, payload := utils.Error("参数错误", utils.CodeParamsError)
		c.JSON(status, payload)
		return
	}
	updates := map[string]any{}
	if req.UserName != "" {
		updates["user_name"] = req.UserName
	}
	if req.UserAvatar != "" {
		updates["user_avatar"] = req.UserAvatar
	}
	if req.UserProfile != "" {
		updates["user_profile"] = req.UserProfile
	}
	if req.UserRole != "" {
		updates["user_role"] = req.UserRole
	}
	if len(updates) == 0 {
		status, payload := utils.Error("无更新内容", utils.CodeParamsError)
		c.JSON(status, payload)
		return
	}
	if err := h.db.Model(&models.User{}).Where("id = ?", req.ID).Updates(updates).Error; err != nil {
		status, payload := utils.Error("更新失败", utils.CodeOperationFail)
		c.JSON(status, payload)
		return
	}
	status, payload := utils.Success(true)
	c.JSON(status, payload)
}

// UserUpdateMy 更新当前用户信息
// @Summary      更新个人信息
// @Description  用户更新自己的信息
// @Tags         user
// @Accept       json
// @Produce      json
// @Param        request  body      userUpdateMyRequest  true  "个人信息"
// @Success      200      {object}  handlers.BoolResponse
// @Failure      400      {object}  utils.Response
// @Router       /user/update/my [post]
func (h *Handler) UserUpdateMy(c *gin.Context) {
	var req userUpdateMyRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		status, payload := utils.Error("参数错误", utils.CodeParamsError)
		c.JSON(status, payload)
		return
	}
	user := middleware.GetLoginUser(c)
	updates := map[string]any{}
	if req.UserName != "" {
		updates["user_name"] = req.UserName
	}
	if req.UserAvatar != "" {
		updates["user_avatar"] = req.UserAvatar
	}
	if req.UserProfile != "" {
		updates["user_profile"] = req.UserProfile
	}
	if len(updates) == 0 {
		status, payload := utils.Error("无更新内容", utils.CodeParamsError)
		c.JSON(status, payload)
		return
	}
	if err := h.db.Model(&models.User{}).Where("id = ?", user.ID).Updates(updates).Error; err != nil {
		status, payload := utils.Error("更新失败", utils.CodeOperationFail)
		c.JSON(status, payload)
		return
	}
	status, payload := utils.Success(true)
	c.JSON(status, payload)
}

// UserGetByID 获取用户信息
// @Summary      获取用户详情
// @Description  根据ID获取用户完整信息
// @Tags         user
// @Accept       json
// @Produce      json
// @Param        id  query    uint  true  "用户ID"
// @Success      200  {object}  handlers.UserModelResponse
// @Failure      404  {object}  utils.Response
// @Router       /user/get/by/id [get]
func (h *Handler) UserGetByID(c *gin.Context) {
	id := c.Query("id")
	var user models.User
	if err := h.db.First(&user, id).Error; err != nil {
		status, payload := utils.Error("未找到", utils.CodeNotFound)
		c.JSON(status, payload)
		return
	}
	status, payload := utils.Success(user)
	c.JSON(status, payload)
}

// UserGetVOByID 获取用户公开信息
// @Summary      获取用户公开信息
// @Description  根据ID获取用户公开信息（不含敏感字段）
// @Tags         user
// @Accept       json
// @Produce      json
// @Param        id  query    uint  true  "用户ID"
// @Success      200  {object}  handlers.UserVOResponse
// @Failure      404  {object}  utils.Response
// @Router       /user/get/vo/by/id [get]
func (h *Handler) UserGetVOByID(c *gin.Context) {
	id := c.Query("id")
	var user models.User
	if err := h.db.First(&user, id).Error; err != nil {
		status, payload := utils.Error("未找到", utils.CodeNotFound)
		c.JSON(status, payload)
		return
	}
	vo := userVO{
		ID:          user.ID,
		UserAccount: user.UserAccount,
		UserName:    user.UserName,
		UserAvatar:  user.UserAvatar,
		UserProfile: user.UserProfile,
		UserRole:    user.UserRole,
	}
	status, payload := utils.Success(vo)
	c.JSON(status, payload)
}

// UserListPage 分页获取用户列表
// @Summary      获取用户列表
// @Description  分页获取所有用户
// @Tags         user
// @Accept       json
// @Produce      json
// @Param        request  body      userQueryRequest  true  "查询条件"
// @Success      200      {object}  handlers.UserListPageResponse
// @Router       /user/list/page [post]
func (h *Handler) UserListPage(c *gin.Context) {
	var req userQueryRequest
	_ = c.ShouldBindJSON(&req)
	current, size := utils.NormalizePage(req.Current, req.PageSize)
	query := h.db.Model(&models.User{})
	if req.UserName != "" {
		query = query.Where("user_name LIKE ?", "%"+req.UserName+"%")
	}
	if req.UserRole != "" {
		query = query.Where("user_role = ?", req.UserRole)
	}
	if req.UserAccount != "" {
		query = query.Where("user_account LIKE ?", "%"+req.UserAccount+"%")
	}
	var total int64
	query.Count(&total)
	var users []models.User
	query.Order("id desc").Limit(size).Offset((current - 1) * size).Find(&users)
	result := utils.PageResult[models.User]{
		Records:  users,
		Total:    total,
		Current:  current,
		PageSize: size,
	}
	status, payload := utils.Success(result)
	c.JSON(status, payload)
}

// UserListPageVO 分页获取用户公开信息列表
// @Summary      获取用户列表（公开信息）
// @Description  分页获取所有用户的公开信息
// @Tags         user
// @Accept       json
// @Produce      json
// @Param        request  body      userQueryRequest  true  "查询条件"
// @Success      200      {object}  handlers.UserVOListPageResponse
// @Router       /user/list/page/vo [post]
func (h *Handler) UserListPageVO(c *gin.Context) {
	var req userQueryRequest
	_ = c.ShouldBindJSON(&req)
	current, size := utils.NormalizePage(req.Current, req.PageSize)
	query := h.db.Model(&models.User{})
	if req.UserName != "" {
		query = query.Where("user_name LIKE ?", "%"+req.UserName+"%")
	}
	var total int64
	query.Count(&total)
	var users []models.User
	query.Order("id desc").Limit(size).Offset((current - 1) * size).Find(&users)
	vos := make([]userVO, 0, len(users))
	for _, user := range users {
		vos = append(vos, userVO{
			ID:          user.ID,
			UserAccount: user.UserAccount,
			UserName:    user.UserName,
			UserAvatar:  user.UserAvatar,
			UserProfile: user.UserProfile,
			UserRole:    user.UserRole,
		})
	}
	result := utils.PageResult[userVO]{
		Records:  vos,
		Total:    total,
		Current:  current,
		PageSize: size,
	}
	status, payload := utils.Success(result)
	c.JSON(status, payload)
}
