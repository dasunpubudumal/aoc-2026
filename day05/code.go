package day05

import (
	_ "embed"
	"fmt"
	"strconv"
	"strings"

	"gonum.org/v1/gonum/stat/combin"
)

//go:embed input/input.txt
var s string

// [9] [*9] [/2] [1->9] [oct] [bksp]
func Sol() {
	machine := Machine{}
	outputs := make(map[string]bool)
	ops, err := machine.GetOperations(Read())
	if err != nil {
		fmt.Println("Error!")
	}
	for _, op := range ops {
		fmt.Printf("%s\n", op.Digit)
	}
	// One by one combinations
	genOne := combin.Combinations(len(ops), 1)
	for _, v := range genOne {
		for _, k := range v {
			output := machine.Perform(ops[k])
			_, ok := outputs[output]
			if !ok {
				outputs[output] = true
			}
		}
	}

	// Combinations of two items
	if len(ops) > 2 {
		genTwo := combin.Combinations(len(ops), 2)
		for _, v := range genTwo {
			// We get elements like [0, 1], [1, 3], etc.
			for _, k := range v {
				output := machine.Perform(ops[k])
				_, ok := outputs[output]
				if !ok {
					outputs[output] = true
				}
			}
		}
	}

	// Combinations of three items
	if len(ops) > 3 {
		genThree := combin.Combinations(len(ops), 3)
		for _, v := range genThree {
			// We get elements like [0, 1], [1, 3], etc.
			for _, k := range v {
				output := machine.Perform(ops[k])
				_, ok := outputs[output]
				if !ok {
					outputs[output] = true
				}
			}
		}
	}

	total := 0
	for k, _ := range outputs {
		total, _ = strconv.Atoi(k)
	}

	fmt.Printf("Total: %d\n", total)
}

func Read() string {
	return strings.TrimSpace(s)
}
