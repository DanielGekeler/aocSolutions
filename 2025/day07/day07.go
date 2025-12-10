package main

import (
	"fmt"
	"os"
	"slices"
	"strings"
)

func main() {
	bytes, _ := os.ReadFile("input.txt")

	lines := slices.Collect(strings.Lines(string(bytes)))
	line0 := strings.TrimSpace(lines[0])
	fmt.Println(line0)
	last, splits := nextLine(line0, line0)
	for _, line := range lines[2:] {
		fmt.Println(last)
		var x int
		last, x = nextLine(last, strings.TrimSpace(line))
		splits += x
	}
	fmt.Println(last)
	fmt.Println(splits)
}

func nextLine(previous, diagram string) (string, int) {
	ret := make([]byte, len(diagram))
	x := 0
	for i, r := range previous {
		if r == '|' && diagram[i] == '^' {
			ret[i-1] = '|'
			ret[i] = '^'
			ret[i+1] = '|'
			x++
		} else if r == 'S' || r == '|' {
			ret[i] = '|'
		} else if ret[i] != '|' {
			ret[i] = '.'
		}
	}
	return string(ret), x
}
