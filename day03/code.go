package day03

import (
	_ "embed"
	"math"
)

//go:embed input/input.txt
var s string

func Sol() int {
	matrix := NewMatrix(Read())
	trees := matrix.GetTrees('#')
	count := 0

	isTree := map[Point]bool{}
	for _, t := range trees {
		isTree[*t] = true
	}

	for i := range trees {
		for j := range trees {
			if i == j {
				continue
			}
			a, b := trees[i], trees[j]
			// row and column dists
			dr, dc := b.Row-a.Row, b.Column-a.Column
			// rotate (dr, dc) by 90°: (-dc, dr)
			// so, new point is b + (-dc + dr)
			c := Point{Row: b.Row - dc, Column: b.Column + dr}
			d := Point{Row: a.Row - dc, Column: a.Column + dr}
			if isTree[c] && isTree[d] {
				count++
			}
		}
	}
	return count / 4

}

func SolPart1() int {
	matrix := NewMatrix(Read())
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
