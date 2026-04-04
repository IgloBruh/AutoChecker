package analyzeResult

import (
	"autocheck/internal/structs"
	"bytes"
	"context"
	"errors"
	"fmt"
	"strings"
)

const (
	StatusSuccess = "OK"
	StatusTLE     = "TLE"
	StatusWA      = "WA"
	StatusRE      = "RE"
)

func AnalyzeResult(ctx context.Context, runErr error, stdout, stderr *bytes.Buffer, testCase structs.TestCase) (string, string, string) {
	var status string
	var errMsg string
	output := stdout.String()

	// 1. Проверка на таймаут (Time Limit Exceeded)
	if errors.Is(ctx.Err(), context.DeadlineExceeded) {
		status = StatusTLE
		errMsg = "Time Limit Exceeded"
		return output, status, errMsg
	}

	// 2. Проверка на ошибки выполнения (Runtime Error)
	if runErr != nil {
		status = StatusRE
		errMsg = stderr.String()
		// Если stderr пустой, но ошибка есть, выводим общую информацию
		if errMsg == "" {
			errMsg = runErr.Error()
		}
		// Добавляем вывод для отладки
		if output != "" {
			errMsg = fmt.Sprintf("%s\nOutput before error: %s", errMsg, output)
		}
		return output, status, errMsg
	}

	// 3. Сравнение результата (Wrong Answer или OK)
	if testCase.Output != "" {
		expected := strings.TrimSpace(testCase.Output)
		actual := strings.TrimSpace(output)

		if expected == actual {
			status = StatusSuccess
		} else {
			status = StatusWA
			errMsg = fmt.Sprintf("Expected: %s\nGot: %s\n", expected, actual)
		}
	} else {
		// Если эталонного файла нет, считаем выполнение успешным
		status = StatusSuccess
	}

	return output, status, errMsg
}
