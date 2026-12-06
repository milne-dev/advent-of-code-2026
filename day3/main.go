package main

import (
	"aoc2026/util"
	"fmt"
)

func main() {
	fmt.Println(PartTwo(util.ReadInputString()))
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

func PartTwo(input string) int {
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

				for k := 1; k < len(lines) && k < len(lines[0]); k++ {
					for rot := 1; rot < k; rot++ {
						// right
						ii, jj := i+rot, j+k-rot
						if ii >= len(lines) || jj >= len(lines[0]) || lines[ii][jj] != '#' {
							continue
						}

						// bot
						ii, jj = ii+k-rot, jj-rot
						if ii >= len(lines) || jj < 0 || lines[ii][jj] != '#' {
							continue
						}

						// left
						ii, jj = ii-rot, jj-k+rot
						if ii < 0 || jj < 0 || lines[ii][jj] != '#' {
							continue
						}

						ans++
					}
				}
			}
		}
	}

	return ans
}
