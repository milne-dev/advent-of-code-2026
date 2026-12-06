package main

import (
	utils "aoc2026"
	"fmt"
	"slices"
)

func main() {
	fmt.Println(PartTwo(utils.ReadInputString()))
}

// roygbv
var dist = map[byte]map[byte]byte{
	'r': map[byte]byte{
		'r': 6,
		'o': 1,
		'y': 2,
		'g': 3,
		'b': 4,
		'v': 5,
	},
	'o': map[byte]byte{
		'r': 5,
		'o': 6,
		'y': 1,
		'g': 2,
		'b': 3,
		'v': 4,
	},
	'y': map[byte]byte{
		'r': 4,
		'o': 5,
		'y': 6,
		'g': 1,
		'b': 2,
		'v': 3,
	},
	'g': map[byte]byte{
		'r': 3,
		'o': 4,
		'y': 5,
		'g': 6,
		'b': 1,
		'v': 2,
	},
	'b': map[byte]byte{
		'r': 2,
		'o': 3,
		'y': 4,
		'g': 5,
		'b': 6,
		'v': 1,
	},
	'v': map[byte]byte{
		'r': 1,
		'o': 2,
		'y': 3,
		'g': 4,
		'b': 5,
		'v': 6,
	},
}

func PartOne(input string) int {
	pos := byte('r')
	var ans int

	for i := range input {
		ans += int(dist[pos][input[i]])
		pos = input[i]
	}

	return ans
}

type rec struct {
	char byte
	dist int
}

var dist2 = map[byte][]rec{}

func init() {
	for k, v := range dist {
		for k2, v2 := range v {
			dist2[k] = append(dist2[k], rec{
				char: k2,
				dist: int(v2),
			})
		}
		slices.SortFunc(dist2[k], func(a, b rec) int {
			return b.dist - a.dist
		})
	}
}

func PartTwo(input string) int {
	pos := byte('r')
	var ans int

	f := make(map[byte]int)

	for i := range input {
		f[input[i]]++
	}

	for range input {
		for _, r := range dist2[pos] {
			if f[r.char] > 0 {
				f[r.char]--
				pos = r.char
				ans += r.dist
				break
			}
		}
	}

	return ans
}
