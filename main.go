package main

import (
	"bufio"
	"fmt"
	"os"
	"strings"
)

func main() {
	// Проверяем количество аргументов
	if len(os.Args) < 2 || len(os.Args) > 3 {
		fmt.Println("Usage: go run . [STRING] [BANNER]")
		fmt.Println("Example: go run . \"Hello\" standard")
		os.Exit(1)
	}

	input := os.Args[1]
	banner := "standard"
	if len(os.Args) == 3 {
		banner = os.Args[2]
	}

	// Загружаем баннер
	asciiArt, err := loadBanner(banner)
	if err != nil {
		fmt.Printf("Error loading banner: %v\n", err)
		os.Exit(1)
	}

	// Генерируем и выводим ASCII art
	result := generateAsciiArt(input, asciiArt)
	fmt.Print(result)
}

func loadBanner(bannerName string) (map[rune][]string, error) {
	filename := "banners/" + bannerName + ".txt"
	file, err := os.Open(filename)
	if err != nil {
		return nil, fmt.Errorf("could not open banner file: %v", err)
	}
	defer file.Close()

	asciiMap := make(map[rune][]string)
	scanner := bufio.NewScanner(file)

	startChar := ' '
	for scanner.Scan() {
		charLines := make([]string, 8)
		for i := 0; i < 8; i++ {
			if !scanner.Scan() {
				break
			}
			charLines[i] = scanner.Text()
		}
		asciiMap[startChar] = charLines
		startChar++
	}

	if err := scanner.Err(); err != nil {
		return nil, err
	}

	return asciiMap, nil
}

func generateAsciiArt(input string, asciiMap map[rune][]string) string {
	lines := strings.Split(input, "\\n")
	var result strings.Builder

	for _, line := range lines {
		if line == "" {
			result.WriteString("\n")
			continue
		}

		// Создаем 8 строк для текущей линии
		artLines := make([]strings.Builder, 8)

		for _, char := range line {
			art, exists := asciiMap[char]
			if !exists {
				// Если символ не найден, используем пробел
				art = asciiMap[' ']
			}

			for i := 0; i < 8; i++ {
				if i < len(art) {
					artLines[i].WriteString(art[i])
				}
			}
		}

		// Добавляем результат
		for i := 0; i < 8; i++ {
			result.WriteString(artLines[i].String())
			result.WriteString("\n")
		}
	}

	return result.String()
}
