package runPython

import (
	"fmt"
	"os"
	"os/exec"
	"strings"
)

func RunPythonCodeInTempDir(code string, dirName string) (string, error) {
	// 1. Создаём временную папку
	fmt.Printf("📁 Создаю папку: %s\n", dirName)
	err := os.Mkdir(dirName, 0755)
	if err != nil {
		return "", fmt.Errorf("не удалось создать папку: %w", err)
	}

	// 3. Переходим в папку
	originalDir, err := os.Getwd()
	if err != nil {
		return "", fmt.Errorf("не удалось получить текущую папку: %w", err)
	}

	err = os.Chdir(dirName)
	if err != nil {
		return "", fmt.Errorf("не удалось перейти в папку: %w", err)
	}

	// Возвращаемся обратно после выполнения
	defer os.Chdir(originalDir)

	// 4. Создаём виртуальное окружение
	fmt.Println("🐍 Создаю виртуальное окружение...")

	cmd := exec.Command("python3", "-m", "venv", "venv")
	output, err := cmd.CombinedOutput()
	if err != nil {
		return "", fmt.Errorf("ошибка создания venv: %w\nВывод: %s", err, string(output))
	}
	fmt.Println("✅ Виртуальное окружение создано")

	// 5. Создаём файл с переданным кодом
	fileName := "main.py"
	fmt.Printf("📝 Создаю файл %s с кодом:\n", fileName)
	fmt.Println(strings.Repeat("-", 50))
	fmt.Println(code)
	fmt.Println(strings.Repeat("-", 50))

	err = os.WriteFile(fileName, []byte(code), 0644)
	if err != nil {
		return "", fmt.Errorf("не удалось создать файл: %w", err)
	}
	fmt.Println("✅ Файл создан")

	return fileName, nil

}
