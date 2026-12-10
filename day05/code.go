package day05

import (
	_ "embed"
	"fmt"
	"strings"
)

//go:embed input/input.txt
var s string

// [9] [*9] [/2] [1->9] [oct] [bksp]
func Sol() {
	machine := Machine{}
	ops, err := machine.GetOperations(Read())
	if err != nil {
		fmt.Println("Error!")
	}
	fmt.Printf("Len ops: %d\n", len(ops))
	for _, op := range ops {
		fmt.Printf("%s\n", op.Digit)
	}
}

func Read() string {
	return strings.TrimSpace(s)
}
