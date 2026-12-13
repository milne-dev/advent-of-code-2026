package main

import (
	"aoc2026/util"
	"testing"
)

func TestPartOne(t *testing.T) {
	a := []util.TestRec{
		{Input: "[9] [*9] [/2] [1->9] [oct] [bksp]", Want: 4268},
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
		{Input: "[9] [*9] [/2] [1->9] [oct] [bksp]", Want: 35332647},
	}

	for _, c := range a {
		got := PartTwo(c.Input)
		if c.Want != got {
			t.Errorf(`PartTwo() want %v, got %v`, c.Want, got)
		}
	}
}
