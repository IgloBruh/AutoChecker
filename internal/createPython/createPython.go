package createPython

import (
	"fmt"
	"log/slog"
	"os"
	"os/exec"
)

func RunPythonCodeInTempDir(code string, dirName string) (string, error) {
	_, er := os.Stat(dirName)
	logger := slog.New(slog.NewTextHandler(os.Stdout, nil))
	if os.IsNotExist(er) {
		// 1. Creating temp directory
		logger.Info(fmt.Sprintf("Creating directory: %s", dirName))
		err := os.Mkdir(dirName, 0755)
		if err != nil {
			return "", fmt.Errorf("can't create directory: %w", err)
		}

		// 2. Change dir to our temp dicrectory
		originalDir, err := os.Getwd()
		if err != nil {
			return "", fmt.Errorf("can't get temp directory: %w", err)
		}

		err = os.Chdir(dirName)
		if err != nil {
			return "", fmt.Errorf("can't move to temp directory: %w", err)
		}

		// going back after all
		defer os.Chdir(originalDir)

		// 3. Creating Python venv
		logger.Info(fmt.Sprintf("Creating Python venv"))

		cmd := exec.Command("python3", "-m", "venv", "venv")
		output, err := cmd.CombinedOutput()
		if err != nil {
			return "", fmt.Errorf("can't create venv: %w\noutput: %s", err, string(output))
		}
		logger.Info(fmt.Sprintf("Created Python venv"))

		// 4. Creating file with given code
		fileName := "main.py"
		logger.Info(fmt.Sprintf("Creating file %s with code:", fileName),
			slog.String("code", code))

		err = os.WriteFile(fileName, []byte(code), 0644)
		if err != nil {
			return "", fmt.Errorf("can't create file: %w", err)
		}
		logger.Info(fmt.Sprintf("File Created"))
		return fileName, nil
	}
	return "", nil
}
