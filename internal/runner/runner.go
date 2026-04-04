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

type RunRequest struct {
	Code    string
	Timeout time.Duration
	Test    int // номер папки с тестами (test1, test2, etc.)
}

type RunResult struct {
	Output    string
	Error     string
	Status    string
	Time      time.Duration
	TestNum   int    // номер теста
	InputFile string // путь к файлу с входными данными
}

// TestCase представляет один тест
type TestCase struct {
	Num    int    // номер теста
	Input  string // входные данные
	Output string // ожидаемый вывод (из output*.txt)
}

// RunAllTests — запускает все тесты для указанного задания в горутинах
func RunAllTests(parentCtx context.Context, req RunRequest) ([]RunResult, error) {
	// 1. Получаем путь к папке с тестами для конкретного задания
	testsDir := filepath.Join("tests", fmt.Sprintf("test%d", req.Test))

	// 2. Проверяем существование папки
	if _, err := os.Stat(testsDir); os.IsNotExist(err) {
		return nil, fmt.Errorf("папка с тестами не найдена: %s", testsDir)
	}

	// 3. Находим все файлы input*.txt
	inputFiles, err := filepath.Glob(filepath.Join(testsDir, "input*.txt"))
	if err != nil {
		return nil, fmt.Errorf("ошибка при поиске файлов: %v", err)
	}

	if len(inputFiles) == 0 {
		return nil, fmt.Errorf("не найдено файлов input*.txt в папке %s", testsDir)
	}

	// 4. Парсим номера тестов из имен файлов и собираем тест-кейсы
	var testCases []TestCase
	for _, file := range inputFiles {
		// Извлекаем номер теста из имени файла inputN.txt
		baseName := filepath.Base(file)
		var testNum int
		_, err := fmt.Sscanf(baseName, "input%d.txt", &testNum)
		if err != nil {
			continue // пропускаем файлы с неправильным форматом
		}

		// Читаем содержимое input файла
		inputData, err := os.ReadFile(file)
		if err != nil {
			return nil, fmt.Errorf("ошибка чтения файла %s: %v", file, err)
		}

		// Ищем соответствующий output файл
		outputFile := filepath.Join(testsDir, fmt.Sprintf("output%d.txt", testNum))
		var outputData string

		if _, err := os.Stat(outputFile); err == nil {
			// Файл output существует, читаем его
			data, err := os.ReadFile(outputFile)
			if err != nil {
				return nil, fmt.Errorf("ошибка чтения файла %s: %v", outputFile, err)
			}
			outputData = string(data)
		} else {
			// Если output файла нет, то проверка WA не будет выполняться
			outputData = ""
		}

		testCases = append(testCases, TestCase{
			Num:    testNum,
			Input:  string(inputData),
			Output: outputData,
		})
	}

	// 5. Запускаем тесты в горутинах
	results := make([]RunResult, len(testCases))
	var wg sync.WaitGroup
	var mu sync.Mutex
	// Создаем временный файл с кодом
	filename, err := runPython.RunPythonCodeInTempDir(req.Code, dirName)

	for i, tc := range testCases {
		wg.Add(1)
		go func(index int, testCase TestCase) {
			defer wg.Done()

			// Создаем контекст с таймаутом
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

			// Подготавливаем команду для запуска
			runCmd := exec.CommandContext(ctx, "python", filepath.Join(dirName, filename))

			// Настраиваем ввод/вывод
			var stdout, stderr bytes.Buffer
			runCmd.Stdin = strings.NewReader(testCase.Input)
			runCmd.Stdout = &stdout
			runCmd.Stderr = &stderr

			// Запускаем код
			start := time.Now()
			runErr := runCmd.Run()
			duration := time.Since(start)

			// Анализируем результат
			var status string
			var errMsg string
			output := stdout.String()

			if ctx.Err() == context.DeadlineExceeded {
				status = StatusTLE
			} else if runErr != nil {
				status = StatusRE
				errMsg = stderr.String()
			} else {
				// Проверяем на WA только если есть ожидаемый вывод
				if testCase.Output != "" {
					// Сравниваем вывод, игнорируя пробелы в конце строк
					expected := strings.TrimRight(testCase.Output, "\n\r\t ")
					actual := strings.TrimRight(output, "\n\r\t ")

					if expected == actual {
						status = StatusSuccess
					} else {
						status = StatusWA
						errMsg = fmt.Sprintf("Expected:\n%s\n\nGot:\n%s", expected, actual)
					}
				} else {
					// Если нет output файла, считаем успешным выполнение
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
	// Удаляем временную папку
	_ = os.RemoveAll(dirName)
	return results, nil
}
