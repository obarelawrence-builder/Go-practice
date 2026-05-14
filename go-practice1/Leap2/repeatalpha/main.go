package main

import "fmt"

func RepeatAlpha(s string) string {
	result := ""

	for i := 0; i < len(s); i++ {
		c := s[i]

		if c >= 'a' && c <= 'z' {
			repeat := int(c-'a') + 1

			for j := 0; j < repeat; j++ {
				result += string(c)
			}

		} else if c >= 'A' && c <= 'Z' {
			repeat := int(c-'A') + 1

			for j := 0; j < repeat; j++ {
				result += string(c)
			}

		} else {
			result += string(c)
		}
	}

	return result
}

func main() {
	fmt.Println(RepeatAlpha("abc"))
	fmt.Println(RepeatAlpha("Choumi."))
	fmt.Println(RepeatAlpha(""))
	fmt.Println(RepeatAlpha("abacadaba 01!"))
}
