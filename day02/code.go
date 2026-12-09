package day02

import (
	_ "embed"
	"strings"
)

//go:embed input/input.txt
var s string

type Node struct {
	Val  rune
	Next *Node
}

func Sol(in string) int {
	v := &Node{Val: 'v', Next: nil}
	b := &Node{Val: 'b', Next: v}
	g := &Node{Val: 'g', Next: b}
	y := &Node{Val: 'y', Next: g}
	o := &Node{Val: 'o', Next: y}
	head := &Node{Val: 'r', Next: o}
	v.Next = head
	curr := head
	totalMoves := 0
	// For each input rune. This is for a fixed input.
	for _, char := range in {
		// Find the number of moves required to reach the input rune from unending sequence roygbv
		moves, currTemp := Distance(curr, char)
		totalMoves += moves
		curr = currTemp
	}
	return totalMoves
}

func SolPart2(in string) int {
	v := &Node{Val: 'v', Next: nil}
	b := &Node{Val: 'b', Next: v}
	g := &Node{Val: 'g', Next: b}
	y := &Node{Val: 'y', Next: g}
	o := &Node{Val: 'o', Next: y}
	head := &Node{Val: 'r', Next: o}
	v.Next = head
	curr := head

	input := []rune(in)
	distance := 0

	j := len(input)
	for j > 0 {
		maxNode, d, maxNodePos := LocalMaxNode(input, curr)
		curr = maxNode
		distance += d
		input = RemoveIndex(input, maxNodePos)
		j -= 1
	}

	return distance
}

// Goes through the input and returns the node with the maximum distance.
func LocalMaxNode(input []rune, current *Node) (*Node, int, int) {
	i := 0
	maxNode := current
	maxDist := 0
	maxNodePosition := 0
	for {
		target := input[i]
		d, n := Distance(current, target)
		if d > maxDist {
			maxDist = d
			maxNode = n
			maxNodePosition = i
		}
		i += 1
		if i+1 > len(input) {
			break
		}
	}
	return maxNode, maxDist, maxNodePosition
}

func RemoveIndex(s []rune, index int) []rune {
	return append(s[:index], s[index+1:]...)
}

func Distance(curr *Node, char rune) (int, *Node) {
	moves := 0
	for {
		// Move through the unending sequence
		curr = curr.Next
		moves++
		if curr.Val == char {
			break
		}
	}
	return moves, curr
}

func Read() string {
	return strings.TrimSpace(s)
}
