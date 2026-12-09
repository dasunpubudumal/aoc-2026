package day03

import (
	_ "embed"
	"math"
)

//go:embed input/input.txt
var s string

func Sol() int {
	matrix := NewMatrix(Read())
	matrix.Display()
	matrix.DisplayDimensions()

	rows, _ := matrix.Dimensions()
	count := 0

	for row := range rows {
		idxesFound := matrix.FindInRow(row, '#')
		if len(idxesFound) < 2 {
			continue
		}
		for i := range len(idxesFound) {
			for j := i + 1; j < len(idxesFound); j++ {
				d := math.Abs(float64(idxesFound[j]) - float64(idxesFound[i]))
				if int(float64(row)+d) > rows-1 {
					break
				}
				valOne := matrix.Get(&Point{
					Row:    int(float64(row) + d),
					Column: idxesFound[i],
				})
				if valOne != '#' {
					continue
				}
				valTwo := matrix.Get(&Point{
					Row:    int(float64(row) + d),
					Column: idxesFound[j],
				})
				if valTwo != '#' {
					continue
				}
				count += 1
			}
		}

	}
	return count
}

func Read() string {
	return s
}
