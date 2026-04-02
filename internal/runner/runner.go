package runner

import (
	"bytes"
	"context"
	"os/exec"
	"time"
)

// Статусы выполнения
const (
	StatusSuccess = "Success"
	StatusTLE     = "Time Limit Exceeded"
	StatusRE      = "Runtime Error"
)

type RunRequest struct {
	CodePath string
	Input    string
	Timeout  time.Duration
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

	// 2. Preparing command
	cmd := exec.CommandContext(ctx, "python3", req.CodePath)

	// 3. Setting up streams
	var stdout, stderr bytes.Buffer
	cmd.Stdin = bytes.NewReader([]byte(req.Input))
	cmd.Stdout = &stdout
	cmd.Stderr = &stderr

	start := time.Now()
	err := cmd.Run()
	duration := time.Since(start)

	// 4. Analyzing result
	return analyzeResult(ctx, err, &stdout, &stderr, duration), nil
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
