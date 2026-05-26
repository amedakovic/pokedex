package main

import "strings"

func cleanInput(text string) []string {
	lower := strings.ToLower(text)
	splitText := strings.Fields(lower)
	return splitText
}
