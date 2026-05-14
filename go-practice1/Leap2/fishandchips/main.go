package main

import (
	"fmt"
)
func FishAndChips(n int) string {
	isBoth := false
	if n%2 == 0 && n%3 == 0 {
		isBoth = true
		return "fish and chips"
	} else if n%2 == 0 && !isBoth {
		return "fish"
	} else if n%3 == 0 && !isBoth {
		return "chips"
	} 
	return "error: non divisible"
}

func main() {
	fmt.Println(FishAndChips(4))
	fmt.Println(FishAndChips(9))
	fmt.Println(FishAndChips(6))
}
