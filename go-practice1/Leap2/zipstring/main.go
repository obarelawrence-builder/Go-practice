package main

// Helper function to turn an integer into a string without using "strconv"
func intToString(n int) string {
	if n == 0 {
		return "0"
	}
	
	var bytes []byte
	for n > 0 {
		remainder := n % 10
		// Convert the digit to its ASCII character value
		bytes = append([]byte{byte('0' + remainder)}, bytes...)
		n = n / 10
	}
	return string(bytes)
}

func ZipString(s string) string {
	if len(s) == 0 {
		return ""
	}

	result := ""
	count := 1

	for i := 1; i < len(s); i++ {
		if s[i] == s[i-1] {
			count++
		} else {
			// Append the manually converted count and the character
			result += intToString(count) + string(s[i-1])
			count = 1 
		}
	}

	// Handle the final sequence
	result += intToString(count) + string(s[len(s)-1])

	return result
}
