package main

import (
	"fmt"
	"os"
	"slices"
	"strings"
)

func main() {
	bytes, _ := os.ReadFile("input.txt")
	total := 0
	for bank := range strings.Lines(string(bytes)) {
		total += calculateMaxJoltage(strings.TrimSpace(bank))
	}
	fmt.Println(total)

	// fmt.Println(calculateMaxJoltage("987654321111111")) // -> 98
	// fmt.Println(calculateMaxJoltage("811111111111119")) // -> 89
	// fmt.Println(calculateMaxJoltage("234234234234278")) // -> 78
	// fmt.Println(calculateMaxJoltage("818181911112111")) // -> 92
}

func calculateMaxJoltage(s string) int {
	batteries := make([]int, len(s))
	for i, r := range s {
		batteries[i] = int(r - '0')
	}

	max := slices.Max(batteries)
	index := slices.Index(batteries, max)

	if index+1 < len(batteries) {
		max2 := slices.Max(batteries[index+1:])
		return 10*max + max2
	} else {
		max2 := slices.Max(batteries[:index])
		return 10*max2 + max
	}
}
