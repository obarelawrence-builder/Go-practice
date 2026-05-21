package main

import (
	"fmt"
)
func Itoa(n int) string{
	result := ""
	for n > 0 {
		digit := n % 10
		result = string(rune(digit+'0')) + result
		n /= 10
	}
	return result
}


func FromTo(from int, to int) string {
	if from > 99 || to > 99 {
		return "Invalid"
	}
	var ans string
	if from > to {
		for i := from; i > 0; i-- {
			if i < 10 {
				ans += "0"+Itoa(i)
				if i != to {
					ans += ", "
				}
			} else if i >= 10 {
				ans += Itoa(i)
				if i != to {
					ans += ", "
				}
			}
		} 
	} else if to > from {
		for i := from; i <= to; i++ {
			if i < 10 {
				ans += "0"+Itoa(i)
				if i != to {
					ans += ", "
				}
			} else if i >= 10 {
				ans += Itoa(i)
				if i != to {
					ans += ", "
				}
			}
		}
	} else {
		ans += Itoa(to)
	}
	return ans
}

func main() {
	fmt.Println(FromTo(1, 20))
	fmt.Println(FromTo(10, 1))
	fmt.Println(FromTo(10, 10))
	fmt.Println(FromTo(100, 10))
}
