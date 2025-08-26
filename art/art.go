package art

import (
	"fmt"
	"os"
	"strconv"
	"strings"
)

// передаем текст и формат функциям строителям
func GenerateAscii(text, format string) (string, error) {
	var result string
	var res []rune
	for _, val := range text {
		if val == '"' {
			res = append(res, 'ф')
		} else {
			res = append(res, val)
		}
	}
	text = string(res)
	res = []rune{}
	processed, err := strconv.Unquote(`"` + text + `"`)
	if err != nil {
		processed = text
	}
	text = processed

	for _, val := range text {
		if val == 'ф' {
			res = append(res, '"')
		} else {
			res = append(res, val)
		}
	}

	text = string(res)

	if err := IsValidAscii(text); err != nil {
		return result, err
	}

	bytes, err := os.ReadFile("banners/" + format + ".txt")
	if err != nil {
		return result, err
	}

	lines := strings.Split(string(bytes), "\n")
	return BuildArt(lines, text)

}

// создаем каждую восьмистрочную строку до \n
func BuildLine(arr []rune, lines []string) string {
	if len(arr) == 0 {
		return ""
	}
	var result string
	for line := 1; line <= 8; line++ {
		for _, r := range arr {
			if r == ' ' {
				result += "      "
				continue
			}
			skip := (r - 32) * 9
			if int(skip)+line >= len(lines) || int(skip) < 0 {
				result += "<?>"
				continue
			}
			result += lines[line+int(skip)]
		}
		if line != 8 {
			result += "\n"
		}
	}
	return result
}

// создаем итоговую строку
func BuildArt(lines []string, input string) (string, error) {
	if len(input) == 0 {
		return "", nil
	}

	var result string
	var arr []rune

	for _, r := range input {
		if r == '\r' {
			continue // игнорируем \r
		}
		if r == '\n' {
			result += BuildLine(arr, lines) + "\n"
			arr = []rune{}
		} else {
			arr = append(arr, r)
		}
	}
	if len(arr) > 0 {
		result += BuildLine(arr, lines) + "\n"
	}

	return result, nil
}

// проверяет валидность входной строки
func IsValidAscii(s string) error {
	for _, val := range s {
		if (val < 32 && val != '\n') || val > 126 {
			return fmt.Errorf("invalid ascii symbols")
		}
	}
	return nil
}
