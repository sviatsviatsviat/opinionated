package core

import (
	"fmt"
	"strings"
)

// Numbers writes record numbers as 0002, 0005, separated by commas.
func Numbers(numbers []int) string {
	words := make([]string, len(numbers))
	for i, n := range numbers {
		words[i] = fmt.Sprintf("%04d", n)
	}
	return strings.Join(words, ", ")
}
