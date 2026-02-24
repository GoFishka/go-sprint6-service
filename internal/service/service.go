package service

import (
	"strings"

	"github.com/GoFishka/go-sprint6-service/pkg/morse"
)

func DetectConvert(code string) string {
	codeCheck := strings.ReplaceAll(string(code), ".", "")
	codeCheck = strings.ReplaceAll(string(codeCheck), "-", "")
	codeCheck = strings.ReplaceAll(string(codeCheck), " ", "")
	if codeCheck == "" {
		return morse.ToText(code)
	}

	return morse.ToMorse(code)
}
