package main
import (
	"strings"

)
	
func CleanInput(text string) []string {
	text = strings.TrimSpace(text)
	result := strings.Split(strings.ToLower(text), " ")
	return result
}
