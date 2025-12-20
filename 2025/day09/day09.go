package main

import (
	"encoding/csv"
	"fmt"
	"math"
	"os"
	"strconv"
)

func main() {
	file, _ := os.Open("input.txt")
	defer file.Close()

	reader := csv.NewReader(file)
	rows, _ := reader.ReadAll()
	tiles := make([][2]int, 0)
	for _, row := range rows {
		x, _ := strconv.Atoi(row[0])
		y, _ := strconv.Atoi(row[1])
		tiles = append(tiles, [2]int{x, y})
	}

	max := 0
	for _, a := range tiles {
		for _, b := range tiles {
			area := calcArea(a, b)
			if area > max {
				max = area
			}
		}
	}
	fmt.Println(max)
}

func calcArea(a, b [2]int) int {
	x := math.Abs(float64(a[0]-b[0])) + 1
	y := math.Abs(float64(a[1]-b[1])) + 1
	return int(x * y)
}
