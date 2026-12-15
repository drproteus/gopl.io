package main

import (
	"fmt"
	"time"
)

func bubbleSort(arr []int) {
	unsortedUntil := len(arr) - 1
	sorted := false 
	for !sorted {
		sorted = true
		for i := range unsortedUntil {
			if arr[i] > arr[i+1] {
				sorted = false
				arr[i], arr[i+1] = arr[i+1], arr[i]
			}
		}
		unsortedUntil--
	}
}

func insertionSort(arr []int) {
	for i := range len(arr) {
		lowestIdx := i
		for j := i + 1; j < len(arr); j++ {
			if arr[j] < arr[lowestIdx] {
				lowestIdx = j
			}
		}
		if lowestIdx != i {
			arr[i], arr[lowestIdx] = arr[lowestIdx], arr[i]
		}
	}
}

