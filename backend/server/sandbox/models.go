package sandbox

type JudgeInfo struct {
	Message string `json:"message"`
	Memory  int64  `json:"memory"`
	Time    int64  `json:"time"`
}

type ExecuteCodeRequest struct {
	InputList []string `json:"inputList"`
	Code      string   `json:"code"`
	Language  string   `json:"language"`
}

type ExecuteCodeResponse struct {
	OutputList []string  `json:"outputList"`
	Message    string    `json:"message"`
	Status     int       `json:"status"` // 1: Success, 2: Error, 3: Timeout
	JudgeInfo  JudgeInfo `json:"judgeInfo"`
}

type ExecuteMessage struct {
	ExitValue    int    `json:"exitValue"`
	Message      string `json:"message"`
	ErrorMessage string `json:"errorMessage"`
	Time         int64  `json:"time"`
	Memory       int64  `json:"memory"`
}

type CodeSandbox interface {
	ExecuteCode(req ExecuteCodeRequest) ExecuteCodeResponse
}
