package utils

import (
	"reflect"
	"testing"
)

const grid = `
..#.
#..#
.##.
`

func TestNewMatrix(t *testing.T) {
	m := NewMatrix(grid)
	want := [][]rune{
		[]rune("..#."),
		[]rune("#..#"),
		[]rune(".##."),
	}
	if !reflect.DeepEqual(m.Rows, want) {
		t.Errorf("Want := %q, got := %q\n", want, m.Rows)
	}
}

func TestNewMatrixTrimsWhitespace(t *testing.T) {
	m := NewMatrix("  ab  \n\n\tcd\n   \n")
	want := [][]rune{[]rune("ab"), []rune("cd")}
	if !reflect.DeepEqual(m.Rows, want) {
		t.Errorf("Want := %q, got := %q\n", want, m.Rows)
	}
}

func TestDimensions(t *testing.T) {
	m := NewMatrix(grid)
	r, c := m.Dimensions()
	if r != 3 || c != 4 {
		t.Errorf("Want := (3, 4), got := (%d, %d)\n", r, c)
	}
}

func TestGet(t *testing.T) {
	m := NewMatrix(grid)
	tests := []struct {
		point Point
		want  rune
	}{
		{Point{0, 0}, '.'},
		{Point{0, 2}, '#'},
		{Point{1, 0}, '#'},
		{Point{2, 3}, '.'},
	}
	for _, tc := range tests {
		if got := m.Get(&tc.point); got != tc.want {
			t.Errorf("Get(%v): want := %q, got := %q\n", tc.point, tc.want, got)
		}
	}
}

func TestGetRow(t *testing.T) {
	m := NewMatrix(grid)
	want := []rune("#..#")
	if got := m.GetRow(1); !reflect.DeepEqual(got, want) {
		t.Errorf("Want := %q, got := %q\n", want, got)
	}
}

func TestGetColumn(t *testing.T) {
	m := NewMatrix(grid)
	want := []rune(".#.")
	if got := m.GetColumn(0); !reflect.DeepEqual(got, want) {
		t.Errorf("Want := %q, got := %q\n", want, got)
	}
}

func TestFindInRow(t *testing.T) {
	m := NewMatrix(grid)
	want := []int{0, 3}
	if got := m.FindInRow(1, '#'); !reflect.DeepEqual(got, want) {
		t.Errorf("Want := %v, got := %v\n", want, got)
	}
}

func TestFindInRowNotFound(t *testing.T) {
	m := NewMatrix(grid)
	if got := m.FindInRow(0, 'x'); len(got) != 0 {
		t.Errorf("Want := [], got := %v\n", got)
	}
}

func TestFindInColumn(t *testing.T) {
	m := NewMatrix(grid)
	want := []int{0, 2}
	if got := m.FindInColumn(2, '#'); !reflect.DeepEqual(got, want) {
		t.Errorf("Want := %v, got := %v\n", want, got)
	}
}

func TestHorizontalDistance(t *testing.T) {
	m := NewMatrix(grid)
	got, err := m.HorizontalDistance(&Point{1, 3}, &Point{2, 0})
	if err != nil {
		t.Fatalf("Unexpected error: %v\n", err)
	}
	if got != 3 {
		t.Errorf("Want := 3, got := %d\n", got)
	}
}

func TestVerticalDistance(t *testing.T) {
	m := NewMatrix(grid)
	got, err := m.VerticalDistance(&Point{0, 3}, &Point{2, 0})
	if err != nil {
		t.Fatalf("Unexpected error: %v\n", err)
	}
	if got != 2 {
		t.Errorf("Want := 2, got := %d\n", got)
	}
}

func TestDistanceOverflow(t *testing.T) {
	m := NewMatrix(grid)
	outside := &Point{10, 10}
	if _, err := m.HorizontalDistance(&Point{0, 0}, outside); err == nil {
		t.Errorf("HorizontalDistance: want error, got nil\n")
	}
	if _, err := m.VerticalDistance(&Point{0, 0}, outside); err == nil {
		t.Errorf("VerticalDistance: want error, got nil\n")
	}
}

func TestGetTrees(t *testing.T) {
	m := NewMatrix(grid)
	got := m.GetTrees('#')
	want := []*Point{{0, 2}, {1, 0}, {1, 3}, {2, 1}, {2, 2}}
	if !reflect.DeepEqual(got, want) {
		t.Errorf("Want := %v, got := %v\n", want, got)
	}
}

func TestVectorAbs(t *testing.T) {
	// (0,0) -> (3,4): squared length is 9 + 16.
	v := &Vector{X: &Point{0, 0}, Y: &Point{3, 4}}
	if got := v.Abs(); got != 25 {
		t.Errorf("Want := 25, got := %d\n", got)
	}
}

func TestVectorDot(t *testing.T) {
	a := &Vector{X: &Point{0, 0}, Y: &Point{1, 2}} // (1, 2)
	b := &Vector{X: &Point{1, 1}, Y: &Point{4, 5}} // (3, 4)
	if got := a.Dot(b); got != 11 {
		t.Errorf("Want := 11, got := %d\n", got)
	}
}

func TestVectorDotPerpendicular(t *testing.T) {
	a := &Vector{X: &Point{0, 0}, Y: &Point{1, 0}}
	b := &Vector{X: &Point{0, 0}, Y: &Point{0, 1}}
	if got := a.Dot(b); got != 0 {
		t.Errorf("Want := 0, got := %d\n", got)
	}
}
