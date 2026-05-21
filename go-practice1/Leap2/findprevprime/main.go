package main

import "fmt"

func FindPrevPrime(nb int) int {
	if nb == 2 {
		return 1
	}
	if nb == 3 {
		return 2
	}
	if nb <= 5 {
		return 3
	}
	var ans int
	for i := 0; i < nb; i++ {
		for j := nb-1; j > 0; j-- {
			if j == ((6*i)+1) || j == ((6*i)-1) {
				ans = j
				break
			}
		}
	}
	return ans
}

func main() {
	fmt.Println(FindPrevPrime(657))
	fmt.Println(FindPrevPrime(4))
}
