package main

import (
	"aoc2026/util"
	"testing"
)

func TestPartOne(t *testing.T) {
	a := []util.TestRec{
		{Input: "rgbrgbrgbr", Want: 3},
		{Input: "?rv", Want: 2},
		{Input: "o??v???y", Want: 5},
		{Input: "??bg?v??", Want: 4},
		{Input: "??b?????", Want: 1},
		{Input: "???", Want: 1},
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
		{Input: "rgbrgbrgbr", Want: 3},
		{Input: "?rv", Want: 2},
		{Input: "o??v???y", Want: 5},
		{Input: "??bg?v??", Want: 4},
		{Input: "??b?????", Want: 1},
		{Input: "???", Want: 1},
		{Input: "rro???g?g?????r???????g???yy?v?o???vb?g???y??v?or????r?o????????r??v?r", Want: 16},
	}

	for _, c := range a {
		got := PartTwo(c.Input)
		if c.Want != got {
			t.Errorf(`PartTwo() want %v, got %v`, c.Want, got)
		}
	}
}
