package handlers

import (
	"backend/internal/models"
	"backend/internal/utils"
)

// ========== User Responses ==========

type UserIDResponse struct {
	Code    int    `json:"code"`
	Data    uint   `json:"data"`
	Message string `json:"message"`
}

type LoginUserVOResponse struct {
	Code    int         `json:"code"`
	Data    loginUserVO `json:"data"`
	Message string      `json:"message"`
}

type UserVOResponse struct {
	Code    int    `json:"code"`
	Data    userVO `json:"data"`
	Message string `json:"message"`
}

type UserModelResponse struct {
	Code    int         `json:"code"`
	Data    models.User `json:"data"`
	Message string      `json:"message"`
}

type UserListPageResponse struct {
	Code    int                           `json:"code"`
	Data    utils.PageResult[models.User] `json:"data"`
	Message string                        `json:"message"`
}

type UserVOListPageResponse struct {
	Code    int                      `json:"code"`
	Data    utils.PageResult[userVO] `json:"data"`
	Message string                   `json:"message"`
}

type BoolResponse struct {
	Code    int    `json:"code"`
	Data    bool   `json:"data"`
	Message string `json:"message"`
}

// ========== Question Responses ==========

type QuestionVOResponse struct {
	Code    int        `json:"code"`
	Data    questionVO `json:"data"`
	Message string     `json:"message"`
}

type QuestionModelResponse struct {
	Code    int             `json:"code"`
	Data    models.Question `json:"data"`
	Message string          `json:"message"`
}

type QuestionListPageResponse struct {
	Code    int                               `json:"code"`
	Data    utils.PageResult[models.Question] `json:"data"`
	Message string                            `json:"message"`
}

type QuestionVOListPageResponse struct {
	Code    int                          `json:"code"`
	Data    utils.PageResult[questionVO] `json:"data"`
	Message string                       `json:"message"`
}

// ========== Post Responses ==========

type PostVOResponse struct {
	Code    int    `json:"code"`
	Data    postVO `json:"data"`
	Message string `json:"message"`
}

type PostVOListPageResponse struct {
	Code    int                      `json:"code"`
	Data    utils.PageResult[postVO] `json:"data"`
	Message string                   `json:"message"`
}

type IntResponse struct {
	Code    int    `json:"code"`
	Data    int    `json:"data"`
	Message string `json:"message"`
}

// ========== Question Submit Responses ==========

type QuestionSubmitVOResponse struct {
	Code    int              `json:"code"`
	Data    questionSubmitVO `json:"data"`
	Message string           `json:"message"`
}

type QuestionSubmitVOListPageResponse struct {
	Code    int                                `json:"code"`
	Data    utils.PageResult[questionSubmitVO] `json:"data"`
	Message string                             `json:"message"`
}

// ========== Helper Types (for request/response documentation) ==========

type StringResponse struct {
	Code    int    `json:"code"`
	Data    string `json:"data"`
	Message string `json:"message"`
}

type IDRequest struct {
	ID uint `json:"id"`
}

type PostIDRequest struct {
	PostID uint `json:"postId"`
}

type UserIDAndPageRequest struct {
	UserID uint `json:"userId"`
	utils.PageRequest
}
