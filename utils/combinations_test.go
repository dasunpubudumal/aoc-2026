package utils

import (
	"reflect"
	"testing"
)

func TestCombinationsWithRepetitions(t *testing.T) {
	values := []int{1, 2, 3, 4}
	combinations := CombinationsWithRep(values, 2)

	want := [][]int{
		{1, 1}, {1, 2}, {1, 3}, {1, 4},
		{2, 1}, {2, 2}, {2, 3}, {2, 4},
		{3, 1}, {3, 2}, {3, 3}, {3, 4},
		{4, 1}, {4, 2}, {4, 3}, {4, 4},
	}
	if !reflect.DeepEqual(combinations, want) {
		t.Errorf("Want := %v, got := %v\n", want, combinations)
	}
}

func TestCombinationsWithRepetitionsCount(t *testing.T) {
	values := []string{"a", "b", "c"}
	combinations := CombinationsWithRep(values, 3)

	want := 27 // 3^3
	if len(combinations) != want {
		t.Errorf("Want := %d, got := %d\n", want, len(combinations))
	}

	seen := make(map[[3]string]bool)
	for _, c := range combinations {
		key := [3]string{c[0], c[1], c[2]}
		if seen[key] {
			t.Errorf("Duplicate sequence: %v\n", c)
		}
		seen[key] = true
	}

	// Order matters: both [a b a] and [a a b] must be present.
	for _, key := range [][3]string{{"a", "b", "a"}, {"a", "a", "b"}} {
		if !seen[key] {
			t.Errorf("Missing sequence: %v\n", key)
		}
	}
}

func TestCombinationsWithRepetitionsZeroK(t *testing.T) {
	combinations := CombinationsWithRep([]int{1, 2}, 0)
	want := [][]int{{}}
	if !reflect.DeepEqual(combinations, want) {
		t.Errorf("Want := %v, got := %v\n", want, combinations)
	}
}

func TestCombinationsWithRepetitionsEmptyItems(t *testing.T) {
	combinations := CombinationsWithRep([]int{}, 2)
	if combinations != nil {
		t.Errorf("Want := nil, got := %v\n", combinations)
	}
}
