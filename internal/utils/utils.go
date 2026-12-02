package utils

import (
	"os"
	"strings"
)

func ReadInput(path string) string {
	b, err := os.ReadFile(path)
	if err != nil {
		panic(err)
	}
	return strings.TrimRight(string(b), "\r\n")
}

func Lines(s string) []string {
	return strings.Split(strings.ReplaceAll(s, "\r\n", "\n"), "\n")
}

func Chars(s string) []string {
	chars := make([]string, len(s))
	for index, char := range s {
		chars[index] = string(char)
	}
	return chars
}
