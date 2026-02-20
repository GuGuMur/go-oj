package sandbox

import (
	"bytes"
	"context"
	"errors"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"time"
)

const globalCodeDirName = "tmpCode"

func RunProcessAndGetMessage(ctx context.Context, cmd *exec.Cmd) ExecuteMessage {
	start := time.Now()
	var stdout bytes.Buffer
	var stderr bytes.Buffer
	cmd.Stdout = &stdout
	cmd.Stderr = &stderr

	err := cmd.Run()
	duration := time.Since(start)

	msg := ExecuteMessage{
		ExitValue:    0,
		Message:      strings.TrimRight(stdout.String(), "\n"),
		ErrorMessage: strings.TrimRight(stderr.String(), "\n"),
		Time:         duration.Milliseconds(),
	}

	if err == nil {
		return msg
	}

	if errors.Is(ctx.Err(), context.DeadlineExceeded) {
		msg.ExitValue = -1
		if msg.ErrorMessage == "" {
			msg.ErrorMessage = "Time Limit Exceeded"
		}
		return msg
	}

	if exitErr, ok := err.(*exec.ExitError); ok {
		msg.ExitValue = exitErr.ExitCode()
		if msg.ErrorMessage == "" {
			msg.ErrorMessage = exitErr.Error()
		}
		return msg
	}

	msg.ExitValue = -1
	if msg.ErrorMessage == "" {
		msg.ErrorMessage = err.Error()
	}
	return msg
}

func saveCodeToFile(code, fileName string) (string, string, error) {
	baseDir := filepath.Join(os.TempDir(), globalCodeDirName)
	if err := os.MkdirAll(baseDir, 0o755); err != nil {
		return "", "", err
	}
	userDir, err := os.MkdirTemp(baseDir, "user-")
	if err != nil {
		return "", "", err
	}
	codePath := filepath.Join(userDir, fileName)
	if err := os.WriteFile(codePath, []byte(code), 0o644); err != nil {
		return "", "", err
	}
	return userDir, codePath, nil
}

func getOutputResponse(executeMessages []ExecuteMessage) ExecuteCodeResponse {
	outputList := make([]string, 0, len(executeMessages))
	maxTime := int64(0)
	for _, msg := range executeMessages {
		if msg.ErrorMessage != "" {
			return ExecuteCodeResponse{
				OutputList: outputList,
				Message:    msg.ErrorMessage,
				Status:     3,
				JudgeInfo:  JudgeInfo{Time: maxTime},
			}
		}
		outputList = append(outputList, msg.Message)
		if msg.Time > maxTime {
			maxTime = msg.Time
		}
	}
	return ExecuteCodeResponse{
		OutputList: outputList,
		Status:     1,
		JudgeInfo:  JudgeInfo{Time: maxTime},
	}
}

func errorResponse(err error) ExecuteCodeResponse {
	if err == nil {
		err = errors.New("unknown error")
	}
	return ExecuteCodeResponse{
		OutputList: []string{},
		Message:    err.Error(),
		Status:     2,
		JudgeInfo:  JudgeInfo{},
	}
}

func pickErrorMessage(msg ExecuteMessage) string {
	if strings.TrimSpace(msg.ErrorMessage) != "" {
		return msg.ErrorMessage
	}
	if strings.TrimSpace(msg.Message) != "" {
		return msg.Message
	}
	return fmt.Sprintf("process exit with code %d", msg.ExitValue)
}
