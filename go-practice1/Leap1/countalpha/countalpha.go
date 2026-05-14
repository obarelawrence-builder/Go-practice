package main

func CountAlpha(s string) int {
	var count int
	for _, i := range s {
		if i >= 'a' && i <= 'z' || i >= 'A' && i <= 'Z' {
			count++
		}
	}
	return count
}
