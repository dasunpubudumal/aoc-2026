package day03

import (
	_ "embed"
)

//go:embed input/input.txt
var s string

func Sol() {
	matrix := NewMatrix(Read())
	matrix.Display()
	matrix.DisplayDimensions()

	rows, columns := matrix.Dimensions()

	for row := range rows {
		idxesFound := matrix.FindInRow(row, '#')
	}

}

func Read() string {
	return s
}
