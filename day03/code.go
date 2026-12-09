package day03

import (
	_ "embed"
	"fmt"
)

//go:embed input/input.txt
var s string

func Sol() {
	matrix := NewMatrix(Read())
	fmt.Println(matrix.Display())
	matrix.DisplayDimensions()
}

func Read() string {
	return s
}
