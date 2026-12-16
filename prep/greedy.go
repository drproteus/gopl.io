package main

import "fmt"

func MinCoins(amount int, denominations []int) int {
	return GreedyCoins(amount, denominations).minCoins
}

func CoinCombinations(amount int, denominations []int) map[int]int {
	return GreedyCoins(amount, denominations).coinCombos
}

type GreedyCoinsResult struct {
	coinCombos map[int]int
	minCoins   int
}

func GreedyCoins(amount int, denominations []int) GreedyCoinsResult {
	var c int
	combos := make(map[int]int)
	remaining := amount
	for i := len(denominations) - 1; i >= 0; i-- {
		d := denominations[i]
		done := false
		for !done {
			if d > remaining {
				done = true
			} else {
				remaining -= d
				combos[d]++
				c++
			}
		}
	}
	if remaining > 0 {
		empty := make(map[int]int)
		return GreedyCoinsResult{empty, -1}
	}
	return GreedyCoinsResult{combos, c}
}

func main() {
	a := MinCoins(42, []int{1, 5, 10, 25, 50})
	fmt.Println(a)
	m := CoinCombinations(42, []int{1, 5, 10, 25, 50})
	for k, v := range m {
		fmt.Println(k, v)
	}
}
