package main

import (
	"os"
	"fmt"
	"strings"
)

func main() {
	if len(os.Args) != 4 {
		return
	}

	inputStr := os.Args[1]
	oldChar := os.Args[2]
	newChar := os.Args[3]

	if len(oldChar) != 1 || len(newChar) != 1 {
		return
	}

	result := strings.ReplaceAll(inputStr, oldChar, newChar)
	fmt.Println(result)
}
