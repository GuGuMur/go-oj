package sandbox

import "errors"

var (
	ErrQueueFull       = errors.New("queue is full")
	ErrInvalidLanguage = errors.New("unsupported language")
	ErrCodeExecution   = errors.New("code execution failed")
	ErrTimeout         = errors.New("execution timeout")
)
