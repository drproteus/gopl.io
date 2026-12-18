package main

import (
	"errors"
	"fmt"
	"strconv"
)

type Stack[T any] struct {
	Items []T
}

type Queue[T any] struct {
	Items []T
}

func (s *Stack[T]) isEmpty() bool {
	return len(s.Items) < 1
}

func (s *Stack[T]) push(item T) {
	s.Items = append([]T{item}, s.Items...)
}

func (s *Stack[T]) pop() (*T, error) {
	if len(s.Items) < 1 {
		return nil, errors.New("empty")
	}
	item := s.Items[0]
	s.Items = s.Items[1:]
	return &item, nil
}

func (q *Queue[T]) isEmpty() bool {
	return len(q.Items) < 1
}

func (q *Queue[T]) enqueue(item T) {
	q.Items = append(q.Items, item)
}

func (q *Queue[T]) dequeue() (*T, error) {
	if len(q.Items) < 1 {
		return nil, errors.New("empty")
	}
	item := q.Items[0]
	q.Items = q.Items[1:]
	return &item, nil
}

func testBasics() {
	test := []int{1, 2, 3, 4, 5}

	q := new(Queue[int])

	for _, t := range test {
		q.enqueue(t)
	}
	fmt.Println(q.Items)
	for {
		x, err := q.dequeue()
		if err != nil {
			break
		}
		fmt.Println(*x)
	}

	s := new(Stack[int])
	for _, t := range test {
		s.push(t)
	}
	fmt.Println(s.Items)
	for {
		x, err := s.pop()
		if err != nil {
			break
		}
		fmt.Println(*x)
	}
}

type GNode[T fmt.Stringer] struct {
	Value T
	// Left  *GNode[T]
	// Right *GNode[T]
	Children []*GNode[T]
}

func (g *GNode[T]) String() string {
	return g.Value.String()
}

func (g *GNode[T]) breadthFirstSearch() error {
	queue := new(Queue[*GNode[T]])
	queue.enqueue(g)
	for !queue.isEmpty() {
		currentNode, err := queue.dequeue()
		if err != nil {
			return err
		}
		fmt.Println((*currentNode).Value)
		for _, child := range (*currentNode).Children {
			queue.enqueue(child)
		}
	}
	return nil
}

func (g *GNode[T]) depthFirstSearch() error {
	stack := new(Stack[*GNode[T]])
	stack.push(g)
	for !stack.isEmpty() {
		currentNode, err := stack.pop()
		if err != nil {
			return err
		}
		fmt.Println((*currentNode).Value)
		for _, child := range (*currentNode).Children {
			stack.push(child)
		}
	}
	return nil
}

type Numba struct {
	Value int
}

func (n *Numba) String() string {
	return strconv.Itoa(n.Value)
}

func NewNumba(x int) *Numba {
	return &Numba{Value: x}
}

func main() {
	testBasics()
	g := new(GNode[*Numba])
	g.Value = NewNumba(10)
	fmt.Println(g.Value)
	g.Children = []*GNode[*Numba]{&GNode[*Numba]{Value: NewNumba(11)}, &GNode[*Numba]{Value: NewNumba(22)}}
	g.Children[0].Children = []*GNode[*Numba]{&GNode[*Numba]{Value: NewNumba(69)}}
	g.Children[1].Children = []*GNode[*Numba]{&GNode[*Numba]{Value: NewNumba(77)}}
	fmt.Println("To the deep")
	g.depthFirstSearch()
	fmt.Println("Across the divide")
	g.breadthFirstSearch()
}
