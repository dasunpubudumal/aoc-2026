package day01

import (
	_ "embed"
	"sort"
	"strconv"
	"strings"
	"fmt"
)

//go:embed input/input.txt
var s string

func Sol(in []string) (int, int) {
	m := make(map[int]int)

	for _, id := range in {
		num, err := strconv.Atoi(id)
		if err != nil {
			continue
		}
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

	return keys[0] * keys[1]* keys[2], keys[len(keys) - 1]* keys[len(keys) - 2]* keys[len(keys) - 3]

}

func Read() []string {
	return strings.Split(strings.Trim(s, ""), "\n")
}
