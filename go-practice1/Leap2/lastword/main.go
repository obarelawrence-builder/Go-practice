package main

import (
	"fmt"
)
func LastWord(s string) string {
	var end int
	var start int
	for i := len(s)-1; i > 0; i-- {
		if (s[i] >= 'a' && s[i] <= 'z') || (s[i] >= 'A' && s[i] <= 'Z') {
			end = i
			break
	    }
	}
	for j := end; j >= 0; j-- {
		if s[j] == ' ' {
			start = j+1
			break
		}
	}
	word := []byte(s[start:end+1])
	return string(word)
}

func main() {
	fmt.Println(LastWord("this        ...       is sparta, then again, maybe    not"))
	fmt.Println(LastWord(" lorem,ipsum "))
	fmt.Println(LastWord(" aws   a   "))
}
