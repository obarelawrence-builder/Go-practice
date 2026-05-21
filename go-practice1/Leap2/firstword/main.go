package main

import (
	"fmt"
)

func FirstWord(s string) string {
	var start int
	var end int
	var gotWord bool
	gotWord = false
	for i, j := range s {
		if (j >= 'a' && j <= 'z') || (j >= 'A' && j <= 'Z') {
			start = i
			gotWord = true
			break
		}
	}

	for i, j := range s[start:] {
		if j == ' ' && gotWord {
			end = i + start
			break
		}
	}

	word := []byte(s[start:end])
	return string(word)
}

func main() {
	fmt.Println(FirstWord("hello there"))
	fmt.Println(FirstWord(""))
	fmt.Println(FirstWord("      a   aws "))
}


