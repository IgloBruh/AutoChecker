package runner

import (
	"autocheck/internal/analyzeResult"
	"autocheck/internal/findTests"
	"autocheck/internal/runTestInContainer"
	"autocheck/internal/structs"
	"context"
	"fmt"
	"sync"
	"time"

	"github.com/docker/docker/client"
)

// RunAllTests — запускает все тесты для указанного задания в горутинах
func RunAllTests(parentCtx context.Context, req structs.RunRequest) ([]structs.RunResult, error) {
	testCases, err := findTests.FindTest(req)
	if err != nil {
		return nil, fmt.Errorf("failed to find tests: %w", err)
	}

	// Инициализируем Docker клиента один раз на весь запуск пачки тестов
	cli, err := client.NewClientWithOpts(client.FromEnv, client.WithAPIVersionNegotiation())
	if err != nil {
		return nil, fmt.Errorf("docker client error: %w", err)
	}
	defer func(cli *client.Client) {
		_ = cli.Close()
	}(cli)

	results := make([]structs.RunResult, len(testCases))
	var wg sync.WaitGroup
	var mu sync.Mutex

	for i, tc := range testCases {
		wg.Add(1)
		go func(index int, testCase structs.TestCase) {
			defer wg.Done()

			// Контекст с таймаутом для конкретного теста
			ctx, cancel := context.WithTimeout(parentCtx, req.Timeout)
			defer cancel()

			// Запускаем код в Docker, передавая общий клиент cli
			start := time.Now()
			stdout, stderr, runErr := runTestInContainer.RunTestInContainer(ctx, cli, req.Code, testCase.Input)
			duration := time.Since(start)

			// Анализируем результат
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
	return results, nil
}
