package main

import (
	"aoc2026/util"
	"fmt"
)

func main() {
	fmt.Println(PartOne(util.ReadInputString()))
}

func PartOne(input string) int {
	lines := util.StringLines(input)

	var ans int

	for i := range lines {
		for j := range lines[i] {
			if lines[i][j] == '#' {
				for k := 1; i+k < len(lines) && j+k < len(lines[0]); k++ {
					if lines[i+k][j+k] == '#' && lines[i][j+k] == '#' && lines[i+k][j] == '#' {
						ans++
					}
				}
			}
		}
	}

	return ans
}
