package main

import (
	"bytes"
	"fmt"
	"os"
	"strings"
)

func main() {
	file, _ := os.ReadFile("input.txt")
	count := 0
	for line := range strings.Lines(string(file)) {
		count += newMethod(strings.TrimSpace(line))
	}
	fmt.Println(count)

	// part 2
	fmt.Println(newMethod(string(bytes.ReplaceAll(file, []byte{'\n'}, nil))))
}

func newMethod(s string) int {
	for i := 1; i < len(s); i++ { // interval
		for j := 0; j < i; j++ { // phase
			color := byte('?')
			for k := j; k < len(s); k += i { // check each
				if s[k] == '?' {
					continue
				}

				if color == '?' {
					color = byte(s[k])
				} else if s[k] != byte(color) {
					goto skip
				}
			}
		}
		return i
	skip:
	}

	return len(s)
}
