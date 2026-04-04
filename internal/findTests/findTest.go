package findTests

import (
	"autocheck/internal/structs"
	"fmt"
	"os"
	"path/filepath"
)

func FindTest(req structs.RunRequest) ([]structs.TestCase, error) {
	// 1. Getting test dir
	testsDir := filepath.Join("tests", fmt.Sprintf("test%d", req.Test))

	// 2. Checking dir existing
	if _, err := os.Stat(testsDir); os.IsNotExist(err) {
		return []structs.TestCase{}, err
	}

	// 3. Finding all input*.txt files
	inputFiles, err := filepath.Glob(filepath.Join(testsDir, "input*.txt"))
	if err != nil {
		return []structs.TestCase{}, err
	}

	if len(inputFiles) == 0 {
		return []structs.TestCase{}, err
	}

	// 4. Making test cases
	var testCases []structs.TestCase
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
			return []structs.TestCase{}, err
		}

		// Finfing output file
		outputFile := filepath.Join(testsDir, fmt.Sprintf("output%d.txt", testNum))
		var outputData string

		if _, err := os.Stat(outputFile); err == nil {
			// If output file exist - reading it
			data, err := os.ReadFile(outputFile)
			if err != nil {
				return []structs.TestCase{}, err
			}
			outputData = string(data)
		} else {
			// If output file doesn't exist - making output empty string
			outputData = ""
		}

		testCases = append(testCases, structs.TestCase{
			Num:    testNum,
			Input:  string(inputData),
			Output: outputData,
		})
	}
	return testCases, nil
}
