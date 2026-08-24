package main

import (
	"strings"
)

func parse_arguments(content string) []string {
	var args []string
	inQuotes := false
	var argBuilder strings.Builder
	for _, char := range content {
		if char == '\'' {
			inQuotes = !inQuotes
			continue
		}
		if inQuotes || (char != ' ' && char != '\n') {
			argBuilder.WriteRune(char)
			continue
		}

		if argBuilder.Len() > 0 {
			args = append(args, argBuilder.String())
			argBuilder.Reset()
		}
	}
	return args
}
