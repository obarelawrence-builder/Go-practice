package main

import (
	"fmt"
	"os"
)

func main() {
	if len(os.Args) != 2 {
		fmt.Println()
		return
	}

	s := os.Args[1]
	result := ""
	inWord := false

	for i := 0; i < len(s); i++ {
		c := s[i]

		if c != ' ' && c != '\t' {
			if inWord && len(result) > 0 && result[len(result)-1] != ' ' {
				// continue current word
			} else if len(result) > 0 && !inWord {
				result += " "
			}

			result += string(c)
			inWord = true
		} else {
			inWord = false
		}
	}

	fmt.Println(result)
}
