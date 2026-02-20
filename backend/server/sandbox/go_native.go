package sandbox

import (
	"context"
	"errors"
	"os"
	"os/exec"
	"strings"
	"time"
)

const goFileName = "main.go"

var goBuildEnv = []string{"GO111MODULE=off"}

// GoNativeCodeSandbox Go语言原生沙箱
type GoNativeCodeSandbox struct {
	TimeOut time.Duration
}

func NewGoNativeCodeSandbox() *GoNativeCodeSandbox {
	return &GoNativeCodeSandbox{TimeOut: 5 * time.Second}
}

func (s *GoNativeCodeSandbox) ExecuteCode(req ExecuteCodeRequest) ExecuteCodeResponse {
	if req.Code == "" {
		return errorResponse(errors.New("code is empty"))
	}
	userDir, _, err := saveCodeToFile(req.Code, goFileName)
	if err != nil {
		return errorResponse(err)
	}
	defer func() { _ = os.RemoveAll(userDir) }()

	compileMsg := s.compileFile(userDir)
	if compileMsg.ExitValue != 0 {
		return ExecuteCodeResponse{
			OutputList: []string{},
			Message:    pickErrorMessage(compileMsg),
			Status:     3,
			JudgeInfo:  JudgeInfo{Time: compileMsg.Time},
		}
	}

	execMessages := s.runFile(userDir, req.InputList)
	return getOutputResponse(execMessages)
}

func (s *GoNativeCodeSandbox) compileFile(userDir string) ExecuteMessage {
	ctx, cancel := context.WithTimeout(context.Background(), s.TimeOut)
	defer cancel()

	cmd := exec.CommandContext(ctx, "go", "build", "-o", "main", goFileName)
	cmd.Dir = userDir
	cmd.Env = append(os.Environ(), goBuildEnv...)
	return RunProcessAndGetMessage(ctx, cmd)
}

func (s *GoNativeCodeSandbox) runFile(userDir string, inputList []string) []ExecuteMessage {
	executeMessageList := make([]ExecuteMessage, 0, len(inputList))
	if len(inputList) == 0 {
		return executeMessageList
	}

	for _, inputArgs := range inputList {
		ctx, cancel := context.WithTimeout(context.Background(), s.TimeOut)
		args := []string{"./main"}
		if strings.TrimSpace(inputArgs) != "" {
			args = append(args, strings.Fields(inputArgs)...)
		}
		cmd := exec.CommandContext(ctx, args[0], args[1:]...)
		cmd.Dir = userDir
		executeMessage := RunProcessAndGetMessage(ctx, cmd)
		cancel()
		executeMessageList = append(executeMessageList, executeMessage)
	}
	return executeMessageList
}
