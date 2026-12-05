package main

import "testing"

func TestPartOne(t *testing.T) {
	input := `57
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

	want := 186276
	got := PartOne(input)
	if want != got {
		t.Errorf(`PartOne() want %v, got %v`, want, got)
	}
}
