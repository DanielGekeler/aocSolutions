package main

import (
	"fmt"
	"os"
	"slices"
	"strconv"
	"strings"
)

func main() {
	counts := make(map[int]int)

	bytes, _ := os.ReadFile("input.txt")
	for rawline := range strings.Lines(string(bytes)) {
		line := strings.TrimSpace(rawline)
		n, _ := strconv.Atoi(line)
		counts[n]++
	}

	kvs := make([]KV, 0, len(counts))
	for k, v := range counts {
		kvs = append(kvs, KV{K: k, V: v})
	}

	slices.SortFunc(kvs, func(a, b KV) int { return b.V - a.V })

	fmt.Println(kvs[0].K * kvs[1].K * kvs[2].K)
}

type KV struct {
	K, V int
}
