package main

import "os"

func main() {
	arguements := os.Args[1:]
	if len(arguements) > 1 {
		return
	}
	var start int
	for _, i := range arguements {	
		for k, j := range i {	
		if (j >= 'a' && j <= 'z') || (j >= 'A' && j <= 'Z') || (j >= '0' && j <= '9') {
			start = k
			break
		}
	}
}
}