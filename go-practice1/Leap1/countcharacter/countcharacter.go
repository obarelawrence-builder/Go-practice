package main

func CountCharacter(s string, c byte) int {
    var count int
	slices := []byte(s)
	for _, i := range slices {
		if i == c {
			count++
		}
	}
	return count
}
