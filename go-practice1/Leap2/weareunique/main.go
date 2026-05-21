package main

import (
	"fmt"
)

func WeAreUnique(str1, str2 string) int {
	// Edge case: If both strings are empty, return -1
	if str1 == "" && str2 == "" {
		return -1
	}

	// Maps to store the unique/distinct characters of each string
	m1 := make(map[rune]bool)
	m2 := make(map[rune]bool)

	// Populate map 1 with distinct characters from str1
	for _, char := range str1 {
		m1[char] = true
	}

	// Populate map 2 with distinct characters from str2
	for _, char := range str2 {
		m2[char] = true
	}

	count := 0

	// Count characters that are in str1 but NOT in str2
	for char := range m1 {
		if !m2[char] {
			count++
		}
	}

	// Count characters that are in str2 but NOT in str1
	for char := range m2 {
		if !m1[char] {
			count++
		}
	}

	return count
}

func main() {
	fmt.Println(WeAreUnique("foo", "boo")) // Output: 2
	fmt.Println(WeAreUnique("", ""))      // Output: -1
	fmt.Println(WeAreUnique("abc", "def")) // Output: 6
}
