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
	start := -1
	for i, v := range arg {
		if v != ' ' && v != '\t' {
			start = i
			break
		}
	}
	if start == -1 {
		return
	}
	var end int
	for i := len(arg) - 1; i >= 0; i-- {
		if arg[i] != ' ' && arg[i] != '\t' {
			end = i + 1
			break
		}
	}
	arg = arg[start:end]

	result := ""
	isSpaced := false
	for _, v := range arg {
		if (v == ' ' || v == '\t') && !isSpaced {
			result += "   "
			isSpaced = true
		} else if v != ' ' && v != '\t' {
			result += string(v)
			isSpaced = false
		}
	}
	
	fmt.Println(result)
}
