package runner

import (
	"autocheck/internal/runPython"
	"bytes"
	"context"
	"fmt"
	"os"
	"os/exec"
	"strings"
	"time"
)

// Статусы выполнения
const (
	StatusSuccess = "Success"
	StatusTLE     = "Time Limit Exceeded"
	StatusRE      = "Runtime Error"
	dirName       = "pyt"
)

type RunRequest struct {
	Code    string
	Input   string
	Timeout time.Duration
}

type RunResult struct {
	Output string
	Error  string
	Status string
	Time   time.Duration
}

// Run — enter point in package
func Run(parentCtx context.Context, req RunRequest) (RunResult, error) {
	// 1. Creating context.WithTimeout fot catching TLE
	ctx, cancel := context.WithTimeout(parentCtx, req.Timeout)

	defer cancel()

	filename, err := runPython.RunPythonCodeInTempDir(req.Code, dirName)

	if err != nil {
		return RunResult{}, err
	}
	var runCmd *exec.Cmd

	runCmd = exec.CommandContext(ctx, "python", dirName+"/"+filename)

	// Настраиваем вывод в реальном времени

	var stdout, stderr bytes.Buffer
	runCmd.Stdin = bytes.NewReader([]byte(req.Input))
	runCmd.Stdout = &stdout
	runCmd.Stderr = &stderr

	start := time.Now()
	err1 := runCmd.Run()
	duration := time.Since(start)
	fmt.Println(strings.Repeat("=", 50))

	fmt.Printf("🗑️  Удаляю папку: %s\n", dirName)
	if err2 := os.RemoveAll(dirName); err2 != nil {
		fmt.Printf("⚠️  Предупреждение: не удалось удалить папку: %v\n", err)
	} else {
		fmt.Println("✅ Папка успешно удалена")
	}

	return analyzeResult(ctx, err1, &stdout, &stderr, duration), err1

}

func analyzeResult(ctx context.Context, err error, out, serr *bytes.Buffer, dur time.Duration) RunResult {
	if ctx.Err() == context.DeadlineExceeded {
		return RunResult{Status: StatusTLE, Time: dur}
	}

	if err != nil {
		return RunResult{
			Status: StatusRE,
			Error:  serr.String(),
			Time:   dur,
		}
	}

	return RunResult{
		Status: StatusSuccess,
		Output: out.String(),
		Time:   dur,
	}
}

// C:/Users/admin/AppData/Local/Microsoft/WindowsApps/python.exe
