package day05

import (
	_ "embed"
	"strings"
)

//go:embed input/input.txt
var s string

func SolPartOne() {
	machine := NewMachine()
	machine.Perform(Read())
}

func Read() string {
	return strings.TrimSpace(s)
}
