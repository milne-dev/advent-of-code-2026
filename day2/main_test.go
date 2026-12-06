package main

import (
	"aoc2026/util"
	"testing"
)

func TestPartOne(t *testing.T) {
	a := []util.TestRec{
		{Input: "obbvb", Want: 16},
		{Input: "roygbv", Want: 11},
		{Input: "vbgyor", Want: 30},
		{Input: "vvvvvv", Want: 35},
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
		{Input: "rybryb", Want: 32},
		{Input: "vrvbvg", Want: 33},
		{Input: "groovyyoyo", Want: 55},
		{Input: "roygbvroygbvroygbv", Want: 103},
	}

	for _, c := range a {
		got := PartTwo(c.Input)
		if c.Want != got {
			t.Errorf(`PartTwo() want %v, got %v`, c.Want, got)
		}
	}
}
