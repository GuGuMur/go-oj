package sandbox

type SubmissionStatus int

const (
	Waiting      SubmissionStatus = 0 // 等待中
	Judging      SubmissionStatus = 1 // 判题中
	Passed       SubmissionStatus = 2 // 通过
	Failed       SubmissionStatus = 3 // 失败
	CompileError SubmissionStatus = 4 // 编译错误
	RuntimeError SubmissionStatus = 5 // 运行时错误
)
