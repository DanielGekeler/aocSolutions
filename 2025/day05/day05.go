package main

import (
	"fmt"
	"os"
	"strconv"
	"strings"
)

func main() {
	bytes, _ := os.ReadFile("input.txt")
	ranges := make([][2]int, 0)
	loaded := false
	fresh := 0

	for line := range strings.Lines(string(bytes)) {
		s := strings.TrimSpace(line)
		if s == "" {
			loaded = true
			continue
		}

		if !loaded {
			a, b, _ := strings.Cut(s, "-")
			start, _ := strconv.Atoi(a)
			stop, _ := strconv.Atoi(b)
			ranges = append(ranges, [2]int{start, stop})
			continue
		}

		id, _ := strconv.Atoi(s)
		if inRange(ranges, id) {
			fresh++
		}
	}

	fmt.Println(fresh)
}

func inRange(ranges [][2]int, id int) bool {
	for _, ra := range ranges {
		if id >= ra[0] && id <= ra[1] {
			return true
		}
	}
	return false
}
