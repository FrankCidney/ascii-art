package functions

import (
	"errors"
	"os"
	"strings"
)

func LoadBanner(path string) (map[rune][]string, error) {
	content, err := os.ReadFile(path)
	if err != nil {
		return nil, err
	}

	lines := strings.Split(string(content), "\n")

	for len(lines) > 0 && lines[0] == "" {
	lines = lines[1:]
}

	banner := make(map[rune][]string)

	char := rune(32)

	for i := 0; i+7 < len(lines) && char <= 126; i += 9 {
		banner[char] = lines[i : i+8]
		char++
	}

	if char != 127 {
		return nil, errors.New("invalid banner format")
	}

	return banner, nil

}
