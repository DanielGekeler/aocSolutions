package main

import (
	"fmt"
	"os"
	"strings"
)

func main() {
	bytes, _ := os.ReadFile("input.txt")
	wall := make([]string, 0)
	for line := range strings.Lines(string(bytes)) {
		wall = append(wall, strings.TrimSpace(line))
	}

	n := 0
	for {
		removable := canRemove(wall)
		if len(removable) == 0 {
			break
		}

		remove(wall, removable)
		n += len(removable)
	}
	fmt.Println(n)
}

func canRemove(wall []string) [][2]int {
	ret := make([][2]int, 0)
	for y, row := range wall {
		for x := 0; x < len(row); x++ {
			if row[x] == '@' && checkWall(wall, x, y) {
				ret = append(ret, [2]int{x, y})
			}
		}
	}

	return ret
}

func remove(wall []string, rolls [][2]int) {
	for _, xy := range rolls {
		x := xy[0]
		y := xy[1]
		out := []rune(wall[y])
		out[x] = 'x'
		wall[y] = string(out)
	}
}

func checkWall(wall []string, x, y int) bool {
	adjacent := 0

	if y > 0 {
		adjacent += checkRow(wall[y-1], x-1, x+1)
	}

	adjacent += checkRow(wall[y], x-1, x+1) - 1

	if y < len(wall[y])-1 {
		adjacent += checkRow(wall[y+1], x-1, x+1)
	}

	return adjacent < 4
}

func checkRow(row string, x0, x1 int) int {
	return strings.Count(row[max(x0, 0):min(x1, len(row)-1)+1], "@")
}
