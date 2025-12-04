package main

import (
	"fmt"
	"strconv"
	"strings"
)

func main() {
	input := []string{
		"L68",
		"L30",
		"R48",
		"L5",
		"R60",
		"L55",
		"L1",
		"L99",
		"R14",
		"L82",
	}

	state := 50
	result := 0

	for _, code := range input {
		n, _ := strconv.Atoi(code[1:])
		if strings.HasPrefix(code, "L") {
			n *= -1
		}

		state = (state + n + 100) % 100

		if state == 0 {
			result++
		}
	}

	fmt.Println(result)
}
