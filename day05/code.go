package day05

import (
	_ "embed"
	"fmt"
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
	for _, op := range ops {
		fmt.Printf("%d", op.Digit)
	}
}

func Read() string {
	return s
}
