package day01

import (
	_ "embed"
	"sort"
	"strconv"
	"strings"
)

//go:embed input/input.txt
var s string

func sol(in []string) int {
	m := make(map[int]int)

	for _, id := range in {
		num, _ := strconv.Atoi(id)
		_, ok := m[num]
		if !ok {
			m[num] = 1
		} else {
			m[num] += 1
		}
	}

	// Obtain the keys
	keys := make([]int, 0, len(m))
	for k := range m {
		keys = append(keys, k)
	}

	// Sort the keys
    sort.SliceStable(keys, func(i, j int) bool{
        return m[keys[i]] > m[keys[j]]
    })

	return int(keys[0]) * keys[1]* keys[2]

}

func read() []string {
	return strings.Split(strings.Trim(s, ""), "\n")
}
