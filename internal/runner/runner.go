package runner

import (
	"autocheck/internal/runPython"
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
	StatusSuccess = "OK"
	StatusTLE     = "TLE"
	StatusRE      = "RE"
	StatusWA      = "WA"
	dirName       = "pyt"
)

// RunRequest request test
type RunRequest struct {
	Code    string
	Timeout time.Duration
	Test    int
}

// RunResult result of test
type RunResult struct {
	Output    string
	Error     string
	Status    string
	Time      time.Duration
	TestNum   int
	InputFile string
}

// TestCase one test
type TestCase struct {
	Num    int    // номер теста
	Input  string // входные данные
	Output string // ожидаемый вывод (из output*.txt)
}

// RunAllTests — запускает все тесты для указанного задания в горутинах
func RunAllTests(parentCtx context.Context, req RunRequest) ([]RunResult, error) {
	// 1. Getting test dir
	testsDir := filepath.Join("tests", fmt.Sprintf("test%d", req.Test))

	// 2. Checking dir existing
	if _, err := os.Stat(testsDir); os.IsNotExist(err) {
		return nil, fmt.Errorf("папка с тестами не найдена: %s", testsDir)
	}

	// 3. Finding all input*.txt files
	inputFiles, err := filepath.Glob(filepath.Join(testsDir, "input*.txt"))
	if err != nil {
		return nil, fmt.Errorf("ошибка при поиске файлов: %v", err)
	}

	if len(inputFiles) == 0 {
		return nil, fmt.Errorf("не найдено файлов input*.txt в папке %s", testsDir)
	}

	// 4. Making test cases
	var testCases []TestCase
	for _, file := range inputFiles {
		// Getting test number from inputN.txt
		baseName := filepath.Base(file)
		var testNum int
		_, err := fmt.Sscanf(baseName, "input%d.txt", &testNum)
		if err != nil {
			continue // пропускаем файлы с неправильным форматом
		}

		// Reading input file
		inputData, err := os.ReadFile(file)
		if err != nil {
			return nil, fmt.Errorf("ошибка чтения файла %s: %v", file, err)
		}

		// Finfing output file
		outputFile := filepath.Join(testsDir, fmt.Sprintf("output%d.txt", testNum))
		var outputData string

		if _, err := os.Stat(outputFile); err == nil {
			// If output file exist - reading it
			data, err := os.ReadFile(outputFile)
			if err != nil {
				return nil, fmt.Errorf("ошибка чтения файла %s: %v", outputFile, err)
			}
			outputData = string(data)
		} else {
			// If output file doesn't exist - making output empty string
			outputData = ""
		}

		testCases = append(testCases, TestCase{
			Num:    testNum,
			Input:  string(inputData),
			Output: outputData,
		})
	}

	// 5. Running tests in goroutines
	results := make([]RunResult, len(testCases))
	var wg sync.WaitGroup
	var mu sync.Mutex
	// Creating temp file with code
	filename, err := runPython.RunPythonCodeInTempDir(req.Code, dirName)

	for i, tc := range testCases {
		wg.Add(1)
		go func(index int, testCase TestCase) {
			defer wg.Done()

			ctx, cancel := context.WithTimeout(parentCtx, req.Timeout)
			defer cancel()

			if err != nil {
				mu.Lock()
				results[index] = RunResult{
					Status:  StatusRE,
					Error:   err.Error(),
					TestNum: testCase.Num,
				}
				mu.Unlock()
				return
			}

			// Preparing command to run
			runCmd := exec.CommandContext(ctx, "python", filepath.Join(dirName, filename))

			// Setting input\output
			var stdout, stderr bytes.Buffer
			runCmd.Stdin = strings.NewReader(testCase.Input)
			runCmd.Stdout = &stdout
			runCmd.Stderr = &stderr

			// Running code
			start := time.Now()
			runErr := runCmd.Run()
			duration := time.Since(start)

			// Analyzing output
			var status string
			var errMsg string
			output := stdout.String()

			if ctx.Err() == context.DeadlineExceeded {
				status = StatusTLE
			} else if runErr != nil {
				status = StatusRE
				errMsg = stderr.String()
			} else {
				// Cheking WA only if we have output file
				if testCase.Output != "" {
					// Comparing output
					expected := strings.TrimRight(testCase.Output, "\n\r\t ")
					actual := strings.TrimRight(output, "\n\r\t ")

					if expected == actual {
						status = StatusSuccess
					} else {
						status = StatusWA
						errMsg = fmt.Sprintf("Expected:\n%s\n\nGot:\n%s", expected, actual)
					}
				} else {
					// If outputfile doesn't exist - OK status
					status = StatusSuccess
				}
			}

			mu.Lock()
			results[index] = RunResult{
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
