package main

import (
	"fmt"
)

func Itoa(n int) string {
	var slices []byte
	var bytslice []byte
	var sign bool
	if n == 0 {
		return "0"
	}
	if n < 0 {
		n *= -1
		sign = true
	}
	for n != 0 {
		slices = append(slices, byte(n%10+'0'))
		n /= 10
	}
	for i := len(slices)-1; i >= 0; i-- {
		bytslice = append(bytslice, slices[i])
	}
	if sign {
		return "-"+string(bytslice)
	}
	return string(bytslice)
}


func main() {
    fmt.Println(Itoa(12345))
    fmt.Println(Itoa(0))
    fmt.Println(Itoa(-1234))
    fmt.Println(Itoa(987654321))
}
