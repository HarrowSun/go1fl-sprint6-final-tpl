package service

import (
	"fmt"
	"strings"

	"github.com/Yandex-Practicum/go1fl-sprint6-final/pkg/morse"
)

func ConvertData(data string) (string, error) {
	if data == "" {
		return "", fmt.Errorf("empty data")
	}

	if isMorseCode(data) {
		return morse.ToText(data), nil
	}

	return morse.ToMorse(data), nil
}

func isMorseCode(s string) bool {
	s = strings.TrimSpace(s)
	if s == "" {
		return false
	}

	for _, char := range s {
		if char != '.' && char != '-' && char != ' ' {
			return false
		}
	}
	return true
}
