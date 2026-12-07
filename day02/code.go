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
	// For each input rune
	for _, char := range in {
		// Find the number of moves required to reach the input rune from unending sequence roygbv
		totalMoves, curr = Find(curr, totalMoves, char)
	}
	return totalMoves
}

func Find(curr *Node, totalMoves int, char rune) (int, *Node) {
	for {
		// Move through the unending sequence
		curr = curr.Next
		totalMoves++
		if curr.Val == char {
			break
		}
	}
	return totalMoves, curr
}

func Read() string {
	return strings.TrimSpace(s)
}
