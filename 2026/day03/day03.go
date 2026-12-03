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
	for i := range lines {
		lines[i] = strings.TrimSpace(lines[i])
	}

	fmt.Println(searchForest(lines, len(lines[0])))
}

func searchForest(forest []string, length int) int {
	n := 0

	for x := 0; x < length-1; x++ {
		for y := 0; y < length-1; y++ {
			for l := 1; l < min(length-x, length-y); l++ {
				if checkSquare(forest, x, y, l) {
					n++
				}
			}
		}
	}

	return n
}

func checkSquare(forest []string, x, y, l int) bool {
	if forest[y][x] != '#' {
		return false
	}
	if forest[y+l][x] != '#' {
		return false
	}
	if forest[y][x+l] != '#' {
		return false
	}
	return forest[y+l][x+l] == '#'
}
