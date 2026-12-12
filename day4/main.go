package main

import (
	"aoc2026/util"
	"fmt"
)

const maxLen = 8

var patterns []string

var chars = [6]byte{'r', 'o', 'y', 'g', 'b', 'v'}

func init() {
	for _, ch := range chars {
		patterns = append(patterns, string(ch))
	}

	var ps int
	for len(patterns[len(patterns)-1]) < maxLen {
		var next []string
		for ; ps < len(patterns); ps++ {
			for _, ch := range chars {
				next = append(next, patterns[ps]+string(ch))
			}
		}
		patterns = append(patterns, next...)
	}
}

func main() {
	fmt.Println(PartOne(util.ReadInputString()))
}

func PartOne(input string) int {
	codes := util.StringLines(input)
	var ans int

	for _, code := range codes {
		ans += processCode(code)
	}

	return ans
}

func processCode(code string) int {
	set := make(map[byte]struct{})

	for i := range code {
		set[code[i]] = struct{}{}
	}

	if len(set) == 0 || len(set) == 1 {
		return 1
	}

	for _, p := range patterns {
		if isMatch(code, p) {
			return len(p)
		}
	}

	return -1
}

func isMatch(code, pattern string) bool {
	var j int
	for i := range code {
		if code[i] != '?' && code[i] != pattern[j] {
			return false
		}
		j++
		if j == len(pattern) {
			j = 0
		}
	}
	return true
}

func PartTwo(input string) int {
	return 0
}
