package day03

import (
	"errors"
	"fmt"
	"math"
	"slices"
	"strings"
)

type Point struct {
	Row, Column int
}

type Vector struct {
	X *Point
	Y *Point
}

func (v *Vector) Abs() int {
	i := v.X
	j := v.Y
	return int(math.Pow(float64(i.Row)-float64(j.Row), 2) + math.Pow(float64(i.Column)-float64(j.Column), 2))
}

func (v *Vector) Dot(x *Vector) int {
	dr1, dc1 := v.Y.Row-v.X.Row, v.Y.Column-v.X.Column
	dr2, dc2 := x.Y.Row-x.X.Row, x.Y.Column-x.X.Column
	return dr1*dr2 + dc1*dc2
}

type Matrix struct {
	Rows [][]rune
}

func NewMatrix(input string) *Matrix {
	splitString := strings.Split(input, "\n")
	rows := [][]rune{}
	for _, row := range splitString {
		if len(strings.TrimSpace(row)) == 0 {
			continue
		}
		rows = append(rows, []rune(strings.TrimSpace(row)))
	}
	return &Matrix{
		Rows: rows,
	}
}

func (m *Matrix) Display() {
	var sb strings.Builder
	for i := range m.Rows {
		fmt.Fprintf(&sb, "%s", string(m.Rows[i]))
		if i < len(m.Rows)-1 {
			fmt.Fprintf(&sb, "%s", "\n")
		}
	}
	fmt.Println(sb.String())
}

func (m *Matrix) Get(point *Point) rune {
	return m.Rows[point.Row][point.Column]
}

func (m *Matrix) GetRow(row int) []rune {
	return m.Rows[row]
}

func (m *Matrix) GetColumn(column int) []rune {
	out := []rune{}
	for i := range m.Rows {
		out = append(out, m.Rows[i][column])
	}
	return out
}

// Finds the target value in a given row and returns the column indexes of where the value is.
func (m *Matrix) FindInRow(rowId int, target rune) []int {
	columns := []int{}
	row := m.GetRow(rowId)
	for i := range row {
		if row[i] == target {
			columns = append(columns, i)
		}
	}
	slices.Sort(columns)
	return columns
}

// Finds the target value in a given column and returns the row indexes of where the value is.
func (m *Matrix) FindInColumn(colId int, target rune) []int {
	rows := []int{}
	column := m.GetColumn(colId)
	for i := range column {
		if column[i] == target {
			rows = append(rows, i)
		}
	}
	slices.Sort(rows)
	return rows
}

func (m *Matrix) HorizontalDistance(p1, p2 *Point) (int, error) {
	r, c := m.Dimensions()
	if p1.Row > r || p2.Row > r || p1.Column > c || p2.Column > c {
		return 0, errors.New("Point overflow.")
	}
	return int(math.Abs(float64(p1.Column) - float64(p2.Column))), nil
}

func (m *Matrix) VerticalDistance(p1, p2 *Point) (int, error) {
	r, c := m.Dimensions()
	if p1.Row > r || p2.Row > r || p1.Column > c || p2.Column > c {
		return 0, errors.New("Point overflow.")
	}
	return int(math.Abs(float64(p1.Row) - float64(p2.Row))), nil
}

func (m *Matrix) Dimensions() (int, int) {
	return len(m.Rows), len(m.Rows[0])
}

func (m *Matrix) DisplayDimensions() {
	r, c := m.Dimensions()
	fmt.Printf("(%d x %d)\n", r, c)
}

func (m *Matrix) GetTrees(point rune) []*Point {
	r, c := m.Dimensions()
	trees := []*Point{}
	for i := range r {
		for j := range c {
			p := &Point{
				Row:    i,
				Column: j,
			}
			if m.Get(p) == '#' {
				trees = append(trees, p)
			}
		}
	}
	return trees
}
