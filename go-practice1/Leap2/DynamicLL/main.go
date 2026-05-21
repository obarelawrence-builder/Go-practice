package main

 import (
	"fmt"
 )

type node struct {
	Data interface{}
	next *node
}
func printList(head *node) {
	current := head
	for current != nil {
		fmt.Printf("%d -> ", current.Data)
		current = current.next
	}
	tail := "nil"
	fmt.Println(tail)
}

func append(Head *node, data interface{}) *node{
	new := &node{Data: data}

	if Head == nil {
		return new
	}
	current := Head
	for current.next != nil {
		current = current.next
	}
	current.next = new
	return Head
}
 func count(head *node) int{
	current := head
	count := 0
	for current != nil {
		current = current.next
		count++
	}
	return count+1
 }
func main() {
	head := node{Data: 30}
	node2 := node{Data: 20}
	node3 := node{Data: 10}

	head.next = &node2
	node2.next = &node3
	append(&head, 19)
	printList(&head)
	fmt.Println(count(&head))
}
