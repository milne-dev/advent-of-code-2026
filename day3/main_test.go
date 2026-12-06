package main

import (
	"aoc2026/util"
	"testing"
)

func TestPartOne(t *testing.T) {
	a := []util.TestRec{
		{Input: `#...#
.....
.....
.....
#...#`, Want: 1},
		{Input: `.#..#
.....
.....
.#..#
.....`, Want: 1},
		{Input: `.....
.....
.##..
.##..
.....`, Want: 1},
		{Input: `#.###
.##.#
##.##
.#.#.
.##.#`, Want: 1},
		{Input: `#..#
.##.
.##.
#..#`, Want: 2},
		{Input: `#...#
.....
..#.#
.....
#.#.#`, Want: 2},
		{Input: `#...#..
.......
..#...#
.......
#...#..
.......
..#...#`, Want: 2},
		{Input: `.##..
.##.#
.....
#.##.
..##.`, Want: 2},
		{Input: `#.#.#
.....
#.#.#
.....
#.#.#`, Want: 5},
		{Input: `#####
#####
#####
#####
#####`, Want: 30},
	}

	for _, c := range a {
		got := PartOne(c.Input)
		if c.Want != got {
			t.Errorf(`PartOne() want %v, got %v`, c.Want, got)
		}
	}
}

func TestPartTwo(t *testing.T) {
	a := []util.TestRec{
		{Input: `#...#
.....
.....
.....
#...#`, Want: 1},
		{Input: `.#...
....#
.....
#....
...#.`, Want: 1},
		{Input: `..#..
.....
#...#
.....
..#..`, Want: 1},
		{Input: `....#..
.......
#......
.......
......#
.......
..#....`, Want: 1},
		{Input: `#..#..#
.......
.......
#..#..#
.......
.......
#..#..#`, Want: 6},
		{Input: `..#....
....#..
.#....#
...#...
#....#.
..#....
....#..`, Want: 6},
		{Input: `#.###
.##.#
##.##
.#.#.
.##.#`, Want: 5},
		{Input: `#######
#######
#######
#######
#######
#######
#######`, Want: 196},
	}

	for _, c := range a {
		got := PartTwo(c.Input)
		if c.Want != got {
			t.Errorf(`PartTwo() want %v, got %v`, c.Want, got)
			t.Errorf("\n%s", c.Input)
		}
	}
}
