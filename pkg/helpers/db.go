package helpers

import (
	"fmt"
	"strings"
)

// function return (?, ?, ....)
func MakeConditionsArray(size, start int) string {
	result := make([]string, size)
	for i := 0; i < size; i++ {
		result[i] = fmt.Sprintf("$%d", i+start)
	}
	return strings.Join(result, ", ")
}
