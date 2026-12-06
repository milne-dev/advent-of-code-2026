package main

import "testing"

type testrec struct {
	input string
	want  int
}

func TestPartOne(t *testing.T) {
	a := []testrec{
		{"obbvb", 16},
		{"roygbv", 11},
		{"vbgyor", 30},
		{"vvvvvv", 35},
	}

	for _, c := range a {
		got := PartOne(c.input)
		if c.want != got {
			t.Errorf(`PartOne() want %v, got %v`, c.want, got)
		}
	}
}

func TestPartTwo(t *testing.T) {
	a := []testrec{
		{"rybryb", 32},
		{"vrvbvg", 33},
		{"groovyyoyo", 55},
		{"roygbvroygbvroygbv", 103},
	}

	for _, c := range a {
		got := PartTwo(c.input)
		if c.want != got {
			t.Errorf(`PartTwo() want %v, got %v`, c.want, got)
		}
	}
}
