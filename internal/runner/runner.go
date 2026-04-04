package runner

import (
	"autocheck/internal/analyzeResult"
	"autocheck/internal/createPython"
	"autocheck/internal/findTests"
	"autocheck/internal/structs"
	"bytes"
	"context"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"sync"
	"time"
)

// Статусы выполнения
const (
	StatusRE = "RE"
	dirName  = "pyt"
)

// RunAllTests — запускает все тесты для указанного задания в горутинах
func RunAllTests(parentCtx context.Context, req structs.RunRequest) ([]structs.RunResult, error) {
	testCases, err := findTests.FindTest(req)
	// 5. Running tests in goroutines
	results := make([]structs.RunResult, len(testCases))
	var wg sync.WaitGroup
	var mu sync.Mutex

	// Creating temp file with code
	filename, err := createPython.RunPythonCodeInTempDir(req.Code, dirName)

	for i, tc := range testCases {
		wg.Add(1)
		go func(index int, testCase structs.TestCase) {
			defer wg.Done()

			ctx, cancel := context.WithTimeout(parentCtx, req.Timeout)
			defer cancel()

			if err != nil {
				mu.Lock()
				results[index] = structs.RunResult{
					Status:  StatusRE,
					Error:   err.Error(),
					TestNum: testCase.Num,
				}
				mu.Unlock()
				return
			}

			// Preparing command to run
			runCmd := exec.CommandContext(ctx, "python", filepath.Join(dirName, filename))

			// Setting input/output
			var stdout, stderr bytes.Buffer
			runCmd.Stdin = strings.NewReader(testCase.Input)
			runCmd.Stdout = &stdout
			runCmd.Stderr = &stderr

			// Running code
			start := time.Now()
			runErr := runCmd.Run()
			duration := time.Since(start)

			output, status, errMsg := analyzeResult.AnalyzeResult(ctx, runErr, &stdout, &stderr, testCase)

			mu.Lock()
			results[index] = structs.RunResult{
				Output:    output,
				Error:     errMsg,
				Status:    status,
				Time:      duration,
				TestNum:   testCase.Num,
				InputFile: fmt.Sprintf("input%d.txt", testCase.Num),
			}
			mu.Unlock()
		}(i, tc)
	}

	wg.Wait()
	// Deleting temp directory
	_ = os.RemoveAll(dirName)
	return results, nil
}
