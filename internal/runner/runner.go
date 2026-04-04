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
	StatusSuccess = "OK"
	StatusTLE     = "TLE"
	StatusRE      = "RE"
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

	// 2. Get filename for interpreting from runPython.RunPythonCodeInTempDir()
	filename, err := runPython.RunPythonCodeInTempDir(req.Code, dirName)
	if err != nil {
		return RunResult{}, err
	}

	// 3. Prepering to run file for check
	var runCmd *exec.Cmd
	runCmd = exec.CommandContext(ctx, "python", dirName+"/"+filename)

	// 4. Setting up stdin and stdout
	var stdout, stderr bytes.Buffer
	runCmd.Stdin = bytes.NewReader([]byte(req.Input))
	runCmd.Stdout = &stdout
	runCmd.Stderr = &stderr

	// 5. running our file
	start := time.Now()
	err1 := runCmd.Run()
	duration := time.Since(start)
	fmt.Println(strings.Repeat("=", 50))

	// 6. After running, deleting dir with file
	fmt.Printf("🗑️  Удаляю папку: %s\n", dirName)
	if err2 := os.RemoveAll(dirName); err2 != nil {
		fmt.Printf("⚠️  Предупреждение: не удалось удалить папку: %v\n", err)
	} else {
		fmt.Println("✅ Папка успешно удалена")
	}

	// 7. Analyzing output
	return analyzeResult(ctx, err1, &stdout, &stderr, duration), err1
}

func analyzeResult(ctx context.Context, err error, out, serr *bytes.Buffer, dur time.Duration) RunResult {
	if ctx.Err() == context.DeadlineExceeded {
		return RunResult{Status: StatusTLE, Time: dur}
	}

	// If we get Error, returning Runtime Error
	if err != nil {
		return RunResult{
			Status: StatusRE,
			Error:  serr.String(),
			Time:   dur,
		}
	}

	// Retturning Ok status
	return RunResult{
		Status: StatusSuccess,
		Output: out.String(),
		Time:   dur,
	}
}
