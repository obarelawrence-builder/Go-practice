package main

import "github.com/01-edu/z01"

func PrintMemory(arr [10]byte) {
	// A lookup string for base-16 (hexadecimal) digits
	hexDigits := "0123456789abcdef"

	// 1. Loop through the array to handle the Hexadecimal output
	for i, b := range arr {
		// Extract the high 4 bits and low 4 bits of the byte
		highNibble := b >> 4
		lowNibble := b & 0x0f

		// Print the two hex characters
		z01.PrintRune(rune(hexDigits[highNibble]))
		z01.PrintRune(rune(hexDigits[lowNibble]))

		// Check formatting based on index
		if i == 3 || i == 7 || i == 9 {
			// End of a line group, print a newline
			z01.PrintRune('\n')
		} else {
			// Inside a line group, separate values with a space
			z01.PrintRune(' ')
		}
	}

	// 2. Loop through the array again to handle the ASCII representation
	for _, b := range arr {
		// Printable ASCII characters fall between space (32) and tilde (126)
		if b >= 32 && b <= 126 {
			z01.PrintRune(rune(b))
		} else {
			// Replace non-printable characters with a dot
			z01.PrintRune('.')
		}
	}
	
	// Final newline at the very end of the output
	z01.PrintRune('\n')
}

func main() {
	// Test case matching the subject example
	arr := [10]byte{'h', 'e', 'l', 'l', 'o', 16, 21, '*'}
	PrintMemory(arr)
}
