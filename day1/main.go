package main

import (
	utils "aoc2026"
	"fmt"
	"strconv"

	"github.com/emirpasic/gods/v2/trees/binaryheap"
)

func main() {
	fmt.Println(PartTwo(utils.ReadInputString()))
}

type rec struct {
	n, f int
}

func PartOne(input string) int {
	lines := utils.StringLines(input)
	m := make(map[int]int)
	for _, line := range lines {
		n, _ := strconv.Atoi(line)
		m[n]++
	}

	h := binaryheap.NewWith(func(a, b rec) int {
		return a.f - b.f
	})

	for n, f := range m {
		if h.Size() < 3 {
			h.Push(rec{n, f})
			continue
		}

		r, _ := h.Peek()
		if f > r.f {
			h.Push(rec{n, f})
			h.Pop()
		}
	}

	ans := 1
	for _, r := range h.Values() {
		ans *= r.n
	}
	return ans
}

func PartTwo(input string) int {
	lines := utils.StringLines(input)
	m := make(map[int]int)
	for _, line := range lines {
		n, _ := strconv.Atoi(line)
		m[n]++
	}

	h := binaryheap.NewWith(func(a, b rec) int {
		return b.f - a.f
	})

	for n, f := range m {
		if h.Size() < 3 {
			h.Push(rec{n, f})
			continue
		}

		r, _ := h.Peek()
		if f < r.f {
			h.Push(rec{n, f})
			h.Pop()
		}
	}

	ans := 1
	for _, r := range h.Values() {
		ans *= r.n
	}
	return ans
}
