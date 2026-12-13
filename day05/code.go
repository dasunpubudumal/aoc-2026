package day05

import (
	_ "embed"
	"strings"
)

//go:embed input/input.txt
var s string

func combinationsWithRep[T any](items []T, k int) [][]T {
	if k <= 0 {
		return [][]T{{}}
	}
	if len(items) == 0 {
		return nil
	}
	var result [][]T
	current := make([]T, k)
	var backtrack func(pos, start int)
	backtrack = func(pos, _ int) {
		if pos == k {
			combo := make([]T, k)
			copy(combo, current)
			result = append(result, combo)
			return
		}
		for i := range len(items) {
			current[pos] = items[i]
			backtrack(pos+1, 0)
		}
	}

	backtrack(0, 0)
	return result
}

// [9] [*9] [/2] [1->9] [oct] [bksp]
func Sol() {
	machine := NewMachine()
	machine.PerformFromString(Read())
}

func Read() string {
	return strings.TrimSpace(s)
}
