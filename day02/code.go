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
		moves, currTemp := Find(curr, char)
		totalMoves += moves
		curr = currTemp
	}
	return totalMoves
}

func Find(curr *Node, char rune) (int, *Node) {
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
