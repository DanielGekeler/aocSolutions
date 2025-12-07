package main

import (
	"fmt"
	"os"
	"regexp"
	"strconv"
	"strings"
)

func main() {
	bytes, _ := os.ReadFile("input.txt")

	regex := regexp.MustCompile(`\s+`)
	numbers := make([][]int, 0)
	for line := range strings.Lines(string(bytes)) {
		var s = regex.ReplaceAllString(strings.TrimSpace(line), " ")
		split := strings.Split(s, " ")

		if split[0] == "*" {
			fmt.Println(calculate(numbers, split))
		}

		row := make([]int, len(split))
		for i, field := range split {
			n, _ := strconv.Atoi(field)
			row[i] = n
		}
		numbers = append(numbers, row)
	}
}

func calculate(numbers [][]int, operations []string) int {
	ret := 0
	for i, op := range operations {
		result := 0
		if op == "*" {
			result = 1
		}

		for _, row := range numbers {
			number := row[i]
			if op == "+" {
				result += number
			} else if op == "*" {
				result *= number
			}
		}
		ret += result
	}
	return ret
}
