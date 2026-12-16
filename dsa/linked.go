package main

import (
	"errors"
	"fmt"
)

type Node[T comparable] struct {
	Value T
	Next  *Node[T]
}

func (n *Node[T]) iter(t chan T) {
	_n := n
	for _n != nil {
		t <- _n.Value
		_n = _n.Next
	}
	close(t)
}

func (n *Node[T]) insert(m T) {
	_n := n
	for _n.Next != nil {
		_n = _n.Next
	}
	_n.Next = &Node[T]{Value: m}
}

func (n *Node[T]) delete(m T) error {
	n1, n2 := n, n.Next
	for n2 != nil {
		if n1.Value == m {
			n1.Next = n2
			n = n2
			return nil
		}
		if n2.Value == m {
			n1.Next = n2.Next
			n2 = nil
			return nil
		}
		n1, n2 = n2, n2.Next
	}
	return errors.New("???")
}

func (n *Node[T]) print() {
	// Kind of a weird way to print with channels, some kind of iterator would be cool.
	t := make(chan T, 0)
	go n.iter(t)
	for x := range t {
		fmt.Printf("%d ", x)
	}
	fmt.Printf("\n")
}

func linkedListDemo() {
	list := Node[int]{Value: 0, Next: nil}
	list.insert(10)
	list.insert(20)
	list.insert(122)
	list.print()
	list.delete(20)
	list.delete(10)
	list.insert(400)
	list.print()
}

func main() {
	linkedListDemo()
}
