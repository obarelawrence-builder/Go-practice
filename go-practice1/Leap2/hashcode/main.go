package main

import "fmt"

func HashCode(dec string) string {
	result := ""

	size := len(dec)

	for i := 0; i < size; i++ {
		hash := (int(dec[i]) + size) % 127
		if hash < 33 {
			hash += 33
		}

		result += string(rune(hash))
	}

	return result
}

func main() {
	fmt.Println(HashCode("A"))
	fmt.Println(HashCode("AB"))
	fmt.Println(HashCode("BAC"))
	fmt.Println(HashCode("Hello World"))
}