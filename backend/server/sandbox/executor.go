package sandbox

import (
	"log"
	"strings"
)

func SandboxFactory(language string) CodeSandbox {
	switch strings.ToLower(language) {
	case "c":
		return NewCNativeCodeSandbox()
	case "cpp", "c++":
		return NewCppNativeCodeSandbox()
	case "go", "golang":
		return NewGoNativeCodeSandbox()
	case "python", "py":
		return NewPythonNativeCodeSandbox()
	case "javascript", "js":
		return NewJsNativeCodeSandbox()
	case "java":
		return NewJavaNativeCodeSandbox()
	default:
		return nil
	}
}

func ExecuteLanguageCode(code, language string, inputs []string) *ExecuteCodeResponse {
	log.Printf("ExecuteLanguageCode called: language=%s, inputs count=%d\n", language, len(inputs))

	sb := SandboxFactory(language)
	if sb == nil {
		log.Printf("Unsupported language: %s\n", language)
		return &ExecuteCodeResponse{
			Status:     2,
			Message:    "Unsupported language: " + language,
			OutputList: []string{},
			JudgeInfo:  JudgeInfo{},
		}
	}
	log.Printf("Sandbox created for language: %s\n", language)

	req := ExecuteCodeRequest{
		Code:      code,
		Language:  language,
		InputList: inputs,
	}

	res := sb.ExecuteCode(req)
	log.Printf("Sandbox execution result: Status=%d, Message=%s, OutputCount=%d\n", res.Status, res.Message, len(res.OutputList))
	return &res
}

type JudgeResult struct {
	SubmitID   uint      `json:"submitId"`
	Status     int       `json:"status"` // 0: Wrong, 1: Accepted
	Message    string    `json:"message"`
	TestOutput []string  `json:"testOutput"`
	JudgeInfo  JudgeInfo `json:"judgeInfo"`
}

func CheckAnswer(output, expected string) bool {
	return strings.TrimSpace(output) == strings.TrimSpace(expected)
}
