package main

import (
	"fmt"
	"strings"
)

func main() {
	const pattern = "roygbv"

	input := "vvvvvv"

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
