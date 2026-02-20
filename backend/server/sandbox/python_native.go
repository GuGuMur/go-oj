package sandbox

import (
	"context"
	"errors"
	"os"
	"os/exec"
	"strings"
	"time"
)

const pythonFileName = "main.py"

type PythonNativeCodeSandbox struct {
	TimeOut time.Duration
}

func NewPythonNativeCodeSandbox() *PythonNativeCodeSandbox {
	return &PythonNativeCodeSandbox{TimeOut: 5 * time.Second}
}

func (s *PythonNativeCodeSandbox) ExecuteCode(req ExecuteCodeRequest) ExecuteCodeResponse {
	if req.Code == "" {
		return errorResponse(errors.New("code is empty"))
	}
	userDir, codePath, err := saveCodeToFile(req.Code, pythonFileName)
	if err != nil {
		return errorResponse(err)
	}
	defer func() { _ = os.RemoveAll(userDir) }()

	compileMsg := s.compileFile(userDir, codePath)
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

func (s *PythonNativeCodeSandbox) compileFile(userDir, codePath string) ExecuteMessage {
	ctx, cancel := context.WithTimeout(context.Background(), s.TimeOut)
	defer cancel()

	cmd := exec.CommandContext(ctx, "python3", "-m", "py_compile", codePath)
	cmd.Dir = userDir
	return RunProcessAndGetMessage(ctx, cmd)
}

func (s *PythonNativeCodeSandbox) runFile(userDir string, inputList []string) []ExecuteMessage {
	executeMessageList := make([]ExecuteMessage, 0, len(inputList))
	if len(inputList) == 0 {
		return executeMessageList
	}

	for _, inputArgs := range inputList {
		ctx, cancel := context.WithTimeout(context.Background(), s.TimeOut)
		args := []string{pythonFileName}
		if strings.TrimSpace(inputArgs) != "" {
			args = append(args, strings.Fields(inputArgs)...)
		}
		cmd := exec.CommandContext(ctx, "python3", args...)
		cmd.Dir = userDir
		executeMessage := RunProcessAndGetMessage(ctx, cmd)
		cancel()
		executeMessageList = append(executeMessageList, executeMessage)
	}
	return executeMessageList
}
