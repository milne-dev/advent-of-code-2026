package main

import "testing"

var input = `57
57
55
57
76
78
57
45
43
78
43
76
43
78
57
45
57
76
43
43
76`

func TestPartOne(t *testing.T) {
	want := 186276
	got := PartOne(input)
	if want != got {
		t.Errorf(`PartOne() want %v, got %v`, want, got)
	}
}

func TestPartTwo(t *testing.T) {
	want := 193050
	got := PartTwo(input)
	if want != got {
		t.Errorf(`PartTwo() want %v, got %v`, want, got)
	}
}
