package day05

import (
	_ "embed"
	"fmt"
	"sort"
	"strconv"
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
	outputs := make(map[int]bool)
	ops, err := machine.GetOperations(Read())
	if err != nil {
		fmt.Println("Error!")
	}
	for _, op := range ops {
		fmt.Printf("%s\n", op.Digit)
	}

	displayOutputs := make(map[int]string)

	performLocal := func(operations []*Operation) {
		machine.PerformAll(operations)
		out, _ := strconv.Atoi(machine.GetValue())
		_, ok := outputs[out]
		if !ok {
			outputs[out] = true
			val, _ := strconv.Atoi(machine.GetValue())
			displayOutputs[val] = machine.GetRawOperations(operations)
		}
		machine.ResetValue()
	}

	sortAndPrintDisplayedOutputs := func(displayedOutputs map[int]string) {
		keys := make([]int, 0, len(displayOutputs))
		for k := range displayOutputs {
			keys = append(keys, k)
		}
		sort.Ints(keys)
		for _, k := range keys {
			if k != 0 {
				fmt.Printf("%d: %s\n", k, displayOutputs[k])
			}
		}
	}

	sumOutputs := func(outputs map[int]bool) {
		total := 0
		for k := range outputs {
			total += k
		}
		fmt.Printf("Total = %d\n", total)
	}

	// // One by one combinations
	if len(ops) > 0 {
		genThree := combinationsWithRep(ops, 1)
		for _, operations := range genThree {
			performLocal(operations)
		}
	}

	// Combinations of three items
	if len(ops) > 2 {
		genThree := combinationsWithRep(ops, 2)
		for _, operations := range genThree {
			performLocal(operations)
		}
	}

	// Combinations of three items
	if len(ops) > 3 {
		genThree := combinationsWithRep(ops, 3)
		for _, operations := range genThree {
			performLocal(operations)
		}
	}

	sortAndPrintDisplayedOutputs(displayOutputs)
	sumOutputs(outputs)

}

func Read() string {
	return strings.TrimSpace(s)
}
