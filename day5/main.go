package main

import (
	"aoc2026/util"
	"fmt"
	"strconv"
	"strings"
)

func main() {
	fmt.Println(PartTwo(util.ReadInputString()))
}

type Operation int

const (
	OpDigit Operation = iota
	OpMultiply
	OpDivide
	OpReplace
	OpOctal
	OpBackspace
)

type OpRec struct {
	Op   Operation
	Args []int
}

func parseOps(input string) []OpRec {
	fields := strings.Fields(input)
	res := make([]OpRec, len(fields))

	for i, f := range fields {
		var op Operation
		var args []int

		switch f[1] {
		case '*':
			op = OpMultiply
		case '/':
			op = OpDivide
		case 'o':
			op = OpOctal
		case 'b':
			op = OpBackspace
		default:
			if strings.Contains(f, "->") {
				op = OpReplace
			} else {
				op = OpDigit
			}
		}

		switch op {
		case OpMultiply, OpDivide:
			n, _ := strconv.Atoi(f[2 : len(f)-1])
			args = append(args, n)
		case OpDigit:
			n, _ := strconv.Atoi(f[1 : len(f)-1])
			args = append(args, n)
		case OpReplace:
			args = make([]int, 2)
			fmt.Sscanf(f[1:len(f)-1], "%d->%d", &args[0], &args[1])
		}

		res[i] = OpRec{
			Op:   op,
			Args: args,
		}
	}

	return res
}

func PartOne(input string) int {
	m := make(map[int]bool)
	search(parseOps(input), 0, 0, 3, m)
	var ans int
	for n := range m {
		ans += n
	}
	return ans
}

func search(ops []OpRec, cur, used, desired int, m map[int]bool) {
	if cur > 0 {
		m[cur] = true
	}

	if used == desired {
		return
	}

	for _, o := range ops {
		switch o.Op {
		case OpDigit:
			search(ops, cur*10+o.Args[0], used+1, desired, m)
		case OpMultiply:
			search(ops, cur*o.Args[0], used+1, desired, m)
		case OpDivide:
			search(ops, cur/o.Args[0], used+1, desired, m)
		case OpReplace:
			bs := []byte(strconv.Itoa(cur))
			for i := range bs {
				if int(bs[i]-'0') == o.Args[0] {
					bs[i] = byte(o.Args[1] + '0')
				}
			}
			n, _ := strconv.Atoi(string(bs))
			search(ops, n, used+1, desired, m)
		case OpOctal:
			n, _ := strconv.Atoi(strconv.FormatInt(int64(cur), 8))
			search(ops, n, used+1, desired, m)
		case OpBackspace:
			search(ops, cur/10, used+1, desired, m)
		}
	}
}

func PartTwo(input string) int {
	m := make(map[int]bool)
	searchp2(parseOps(input), 0, m)
	var ans int
	for n := range m {
		ans += n
	}
	return ans
}

const MAX_CAND = 9999

func searchp2(ops []OpRec, cur int, m map[int]bool) {
	if cur > MAX_CAND || m[cur] {
		return
	}

	m[cur] = true

	for _, o := range ops {
		switch o.Op {
		case OpDigit:
			searchp2(ops, cur*10+o.Args[0], m)
		case OpMultiply:
			searchp2(ops, cur*o.Args[0], m)
		case OpDivide:
			searchp2(ops, cur/o.Args[0], m)
		case OpReplace:
			bs := []byte(strconv.Itoa(cur))
			for i := range bs {
				if int(bs[i]-'0') == o.Args[0] {
					bs[i] = byte(o.Args[1] + '0')
				}
			}
			n, _ := strconv.Atoi(string(bs))
			searchp2(ops, n, m)
		case OpOctal:
			n, _ := strconv.Atoi(strconv.FormatInt(int64(cur), 8))
			searchp2(ops, n, m)
		case OpBackspace:
			searchp2(ops, cur/10, m)
		}
	}
}
