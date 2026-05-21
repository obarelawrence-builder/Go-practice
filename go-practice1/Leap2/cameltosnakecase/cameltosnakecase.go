package main

import (
	"fmt"
)

func isUpper(c byte) bool {
	if c >= 'A' && c <= 'Z' {
		return true
	} else {
		return false
	}
}
func isLower(c byte) bool {
	if c >= 'a' && c <= 'z' {
		return true
	} else {
		return false
	}
}
func isCamel(s string) bool {
	qualified := true
	for i := range s {
		if !isUpper(s[i]) && !isLower(s[i]) {
			qualified = false
		}
		if i > 0 && isUpper(s[i]) && isUpper(s[i-1]) {
			qualified = false
			break
		}
	}
	return qualified
}

func CamelToSnakeCase(s string) string {
	result := ""
	for i := range s {
		c := s[i]
		if i > 0 && isUpper(c) && isLower(s[i-1]) && isCamel(s) {
			result += "_"
		}
		result += string(c)
	}
	return result
}

func main() {
	fmt.Println(CamelToSnakeCase("HelloWorld"))
	fmt.Println(CamelToSnakeCase("helloWorld"))
	fmt.Println(CamelToSnakeCase("camelCase"))
	fmt.Println(CamelToSnakeCase("HbhvgUggvggfdeJhgshgfBbgdgd"))
	fmt.Println(CamelToSnakeCase("camelToSnakeCase"))
	fmt.Println(CamelToSnakeCase("hey2"))
}
