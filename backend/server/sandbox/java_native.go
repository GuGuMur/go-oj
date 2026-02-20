package sandbox

import (
	"context"
	"errors"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"time"
)

const javaFileName = "Main.java"

type JavaNativeCodeSandbox struct {
	TimeOut time.Duration
}

func NewJavaNativeCodeSandbox() *JavaNativeCodeSandbox {
	return &JavaNativeCodeSandbox{TimeOut: 5 * time.Second}
}

func (s *JavaNativeCodeSandbox) ExecuteCode(req ExecuteCodeRequest) ExecuteCodeResponse {
	if req.Code == "" {
		return errorResponse(errors.New("code is empty"))
	}
	userDir, codePath, err := s.saveJavaCodeToFile(req.Code)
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

func (s *JavaNativeCodeSandbox) saveJavaCodeToFile(code string) (string, string, error) {
	baseDir := filepath.Join(os.TempDir(), globalCodeDirName)
	if err := os.MkdirAll(baseDir, 0o755); err != nil {
		return "", "", err
	}
	userDir, err := os.MkdirTemp(baseDir, "user-")
	if err != nil {
		return "", "", err
	}
	codePath := filepath.Join(userDir, javaFileName)
	if err := os.WriteFile(codePath, []byte(code), 0o644); err != nil {
		return "", "", err
	}
	return userDir, codePath, nil
}

func (s *JavaNativeCodeSandbox) compileFile(userDir, codePath string) ExecuteMessage {
	ctx, cancel := context.WithTimeout(context.Background(), s.TimeOut)
	defer cancel()

	cmd := exec.CommandContext(ctx, "javac", "-encoding", "utf-8", codePath)
	cmd.Dir = userDir
	return RunProcessAndGetMessage(ctx, cmd)
}

func (s *JavaNativeCodeSandbox) runFile(userDir string, inputList []string) []ExecuteMessage {
	executeMessageList := make([]ExecuteMessage, 0, len(inputList))
	if len(inputList) == 0 {
		return executeMessageList
	}

	for _, inputArgs := range inputList {
		ctx, cancel := context.WithTimeout(context.Background(), s.TimeOut)
		args := []string{"-Xmx256m", "-Dfile.encoding=UTF-8", "-cp", userDir, "Main"}
		if strings.TrimSpace(inputArgs) != "" {
			args = append(args, strings.Fields(inputArgs)...)
		}
		cmd := exec.CommandContext(ctx, "java", args...)
		cmd.Dir = userDir
		executeMessage := RunProcessAndGetMessage(ctx, cmd)
		cancel()
		executeMessageList = append(executeMessageList, executeMessage)
	}
	return executeMessageList
}
