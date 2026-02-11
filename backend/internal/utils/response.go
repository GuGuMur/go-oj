package utils

import "net/http"

type BaseResponse[T any] struct {
	Code    int    `json:"code"`
	Data    T      `json:"data"`
	Message string `json:"message"`
}

// Swagger文档使用的响应类型
type Response struct {
	Code    int    `json:"code"`
	Data    any    `json:"data"`
	Message string `json:"message"`
}

const (
	CodeSuccess       = 0
	CodeParamsError   = 40000
	CodeNoAuth        = 40100
	CodeForbidden     = 40300
	CodeNotFound      = 40400
	CodeSystemError   = 50000
	CodeOperationFail = 50001
)

func Success[T any](data T) (int, BaseResponse[T]) {
	return http.StatusOK, BaseResponse[T]{Code: CodeSuccess, Data: data, Message: "ok"}
}

func Error(message string, code int) (int, BaseResponse[any]) {
	return http.StatusOK, BaseResponse[any]{Code: code, Data: nil, Message: message}
}
