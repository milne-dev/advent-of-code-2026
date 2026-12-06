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
