package main

import (
	"fmt"
	"os"
)

func main() {
	if len(os.Args) != 2 {
		return
	}

	arg := os.Args[1]
	var words []string
	currentWord := ""

	// Extract individual words ignoring any sequence of spaces or tabs
	for i := 0; i < len(arg); i++ {
		if arg[i] == ' ' || arg[i] == '\t' {
			if currentWord != "" {
				words = append(words, currentWord)
				currentWord = ""
			}
		} else {
			currentWord += string(arg[i])
		}
	}
	if currentWord != "" {
		words = append(words, currentWord)
	}

	// Reconstruct the string with 3 spaces separating each word
	result := ""
	for i, word := range words {
		result += word
		if i < len(words)-1 {
			result += "   "
		}
	}

	// Output the formatted string if valid words exist
	if len(words) > 0 {
		fmt.Println(result)
	}
}
