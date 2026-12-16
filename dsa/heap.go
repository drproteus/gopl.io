package main

import (
	"errors"
	"fmt"
	"math/rand"
)

type Element interface {
	Priority() int
}

type Heap[T Element] struct {
	elements []T
}

func (h *Heap[T]) hasLowerPriority(x, y Element) bool {
	return x.Priority() < y.Priority()
}

func (h *Heap[T]) hasHigherPriority(x, y Element) bool {
	return x.Priority() > y.Priority()
}

func (h *Heap[T]) leftChildIndex(index int) int {
	return index*2 + 1
}

func (h *Heap[T]) parentIndex(index int) int {
	return (index - 1) / 2
}

func (h *Heap[T]) insert(element T) {
	h.elements = append(h.elements, element)
	h.bubbleUp(len(h.elements) - 1)
}

func (h *Heap[T]) bubbleUp(index int) {
	el := h.elements[index]
	for index > 0 {
		parentIndex := h.parentIndex(index)
		parent := h.elements[parentIndex]
		if h.hasHigherPriority(el, parent) {
			h.elements[index] = parent
			index = parentIndex
		} else {
			break
		}
	}
	h.elements[index] = el
}

func (h *Heap[T]) top() (*T, error) {
	if len(h.elements) < 1 {
		return nil, errors.New("oh no")
	} else {
		el := h.elements[0]
		h.elements = h.elements[1:]
		if len(h.elements) >= 1 {
			h.pushDown(0)
		}
		return &el, nil
	}
}

func (h *Heap[T]) highestPriorityChildIndex(index int) int {
	firstIndex := h.leftChildIndex(index)
	if firstIndex >= len(h.elements) {
		return -1
	}
	if firstIndex+1 >= len(h.elements) {
		return firstIndex
	}
	if h.hasHigherPriority(h.elements[firstIndex], h.elements[firstIndex+1]) {
		return firstIndex
	} else {
		return firstIndex + 1
	}
}

func (h *Heap[T]) pushDown(index int) {
	el := h.elements[index]
	currentIndex := index
	for {
		childIndex := h.highestPriorityChildIndex(currentIndex)
		if childIndex < 0 {
			break
		}
		if h.hasLowerPriority(el, h.elements[childIndex]) {
			h.elements[currentIndex] = h.elements[childIndex]
			currentIndex = childIndex
		} else {
			break
		}
	}
	h.elements[currentIndex] = el
}

type Numba struct {
	value int
}

func (n *Numba) Priority() int {
	return n.value
}

func main() {
	h := new(Heap[*Numba])
	for range 5 {
		h.insert(&Numba{value: rand.Int()})
	}
	fmt.Println("Elements:")
	for i, n := range h.elements {
		fmt.Println("\t", n.value, "\t", i)
	}
	for range 2 {
		tp, _ := h.top()
		t := **tp
		fmt.Println("Taking the top:")
		fmt.Println("\t", t.value)
		fmt.Println("Remaining elements:")
		for i, n := range h.elements {
			fmt.Println("\t", n.value, "\t", i)
		}
	}
}
