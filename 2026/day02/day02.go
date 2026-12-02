package main

import (
	"fmt"
	"slices"
	"strings"
)

func main() {
	input := "roygbvroygbvroygbv"

	xs := []rune(input)
	slices.SortFunc(xs, func(a, b rune) int {
		const sort_pattern = "rvbgyo"
		return strings.IndexRune(sort_pattern, a) - strings.IndexRune(sort_pattern, b)
	})

	fmt.Println(string(xs))

	part1(string(xs))
}

func part1(input string) {
	const pattern = "roygbv"

	steps := 0
	for _, c := range input {
		pos := steps % len(pattern)
		target := strings.IndexRune(pattern, c)

		if target > pos {
			steps += target - pos
		} else {
			steps += len(pattern) - pos + target
		}
	}

	fmt.Println(steps)
}
