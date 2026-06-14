package main

import "fmt"

type node struct {
	value int
	next  *node
}
type linklist struct {
	head   *node
	length int
}

func (l *linklist) prepend(n *node) {
	second := l.head
	l.head = n
	l.head.next = second
	l.length++

}

func main() {
	mylist := linklist{}
	node1 := &node{value: 007}
	node2 := &node{value: 21}
	node3 := &node{value: 65}
	mylist.prepend(node1)
	mylist.prepend(node2)
	mylist.prepend(node3)
	fmt.Println("this is linked list", mylist)
}
