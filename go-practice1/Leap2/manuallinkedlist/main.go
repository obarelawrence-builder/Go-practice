package main

import (
	"fmt"
)

type node struct {
	Data interface{}
	next *node
}

func main() {
	node1 := node{Data: 10}
	node2 := node{Data: 20}
	node3 := node{Data: 30}
	node4 := node{Data: 40}

	node1.next = &node2
	node2.next = &node3
	node3.next = &node4

	fmt.Println(node1.Data)
	fmt.Println(node1.next.Data)
	fmt.Println(node1.next.next.Data)
	fmt.Println(node1.next.next.next.Data)
	fmt.Println(node2.next.next.Data)
	fmt.Println(node2.Data)
	fmt.Println(node3.next.Data)
	fmt.Println(node2.Data)
}
