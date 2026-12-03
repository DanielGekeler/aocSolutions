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

	fmt.Println(searchForest(lines, len(lines[0])) + searchTilted(lines, len(lines[0])))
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

// .#...  .1... 1->2 tilt_x
// ....#  ....2  \>2  tilt_y
// .....  .....
// #....  4....
// ...#.  ...3.

func searchTilted(forest []string, length int) int {
	n := 0

	for y1 := 0; y1 < length-1; y1++ {
		for x1 := 0; x1 < length-1; x1++ {
			if forest[y1][x1] != '#' {
				continue // no P1
			}

			for y2 := y1 + 1; y2 < length; y2++ {
				for x2 := x1 + 1; x2 < length; x2++ {
					if forest[y2][x2] != '#' {
						continue // no P2
					}

					tilt_x := x2 - x1
					tilt_y := y2 - y1
					if (x1-tilt_y) < 0 || (y1+tilt_x+tilt_y) >= length {
						continue
					}
					if checkTiltedSquare(forest, x1, y1, tilt_x, tilt_y) {
						n++
					}
				}
			}
		}
	}

	return n
}

func checkTiltedSquare(forest []string, x, y, tilt_x, tilt_y int) bool {
	px4 := x - tilt_y
	py4 := y + tilt_x
	if forest[py4][px4] != '#' { // no P4
		return false
	}

	return forest[py4+tilt_y][px4+tilt_x] == '#' // P3
}
