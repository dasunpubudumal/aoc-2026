package main

import (
	"fmt"
	"github.com/dasunpubudumal/aoc-2026/day01"
)

func main() {
	max, min := day01.Sol(day01.Read())
	fmt.Printf("Answer min: %d, max: %d\n", min, max)
}

