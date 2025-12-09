package main

import (
	"fmt"
	"os"
	"regexp"
	"slices"
	"strconv"
	"strings"
)

func main() {
	bytes, _ := os.ReadFile("input.txt")
	lines := slices.Collect(strings.Lines(string(bytes)))

	numbers := make([][]int, 0, len(lines)-1)

	problem := make([]int, 0)
	for i := range lines[len(lines)-1] { // for each column
		number := make([]byte, 0, len(lines)-1)
		for _, line := range lines[:len(lines)-1] {
			if x := line[i]; x != ' ' && x != '\n' {
				number = append(number, x)
			}
		}

		if len(number) > 0 {
			n, _ := strconv.Atoi(string(number))
			problem = append(problem, n)
		} else {
			numbers = append(numbers, problem)
			problem = make([]int, 0)
		}
	}

	regex := regexp.MustCompile(`\s+`)
	var s = regex.ReplaceAllString(strings.TrimSpace(lines[len(lines)-1]), " ")
	split := strings.Split(s, " ")
	fmt.Println(calculate(numbers, split))
}

func calculate(numbers [][]int, operations []string) int {
	ret := 0
	for i, op := range operations {
		result := 0
		if op == "*" {
			result = 1
		}

		for _, number := range numbers[i] {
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
