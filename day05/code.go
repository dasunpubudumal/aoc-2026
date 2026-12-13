package day05

import (
	_ "embed"
	"fmt"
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
	backtrack = func(pos, start int) {
		if pos == k {
			combo := make([]T, k)
			copy(combo, current)
			result = append(result, combo)
			return
		}
		for i := start; i < len(items); i++ {
			current[pos] = items[i]
			backtrack(pos+1, i) // pass i (not i+1) to allow repeats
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

	// // One by one combinations
	if len(ops) > 0 {
		genThree := combinationsWithRep(ops, 1)
		// We get elements like [0, 1, 2], [1, 3, 4], etc.
		for _, operations := range genThree {
			fmt.Println(machine.GetRawOperations(operations))
			// Calculates value for each combination
			machine.PerformAll(operations)
			out, _ := strconv.Atoi(machine.GetValue())
			_, ok := outputs[out]
			if !ok {
				outputs[out] = true
			}
			machine.ResetValue()
		}
	}

	// Combinations of three items
	if len(ops) > 2 {
		genThree := combinationsWithRep(ops, 2)
		// We get elements like [0, 1, 2], [1, 3, 4], etc.
		for _, operations := range genThree {
			fmt.Println(machine.GetRawOperations(operations))
			// Calculates value for each combination
			machine.PerformAll(operations)
			out, _ := strconv.Atoi(machine.GetValue())
			_, ok := outputs[out]
			if !ok {
				outputs[out] = true
			}
			machine.ResetValue()
		}
	}

	// Combinations of three items
	if len(ops) > 3 {
		genThree := combinationsWithRep(ops, 3)
		// We get elements like [0, 1, 2], [1, 3, 4], etc.
		for _, operations := range genThree {
			fmt.Println(machine.GetRawOperations(operations))
			// Calculates value for each combination
			machine.PerformAll(operations)
			out, _ := strconv.Atoi(machine.GetValue())
			_, ok := outputs[out]
			if !ok {
				outputs[out] = true
			}
			machine.ResetValue()
		}
	}

	total := 0
	for k, _ := range outputs {
		total += k
	}

	fmt.Printf("Total = %d\n", total)

}

func Read() string {
	return strings.TrimSpace(s)
}
