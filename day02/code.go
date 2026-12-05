package day02

import (
	"strings"
	_ "embed"
	"github.com/dasunpubudumal/aoc-2026/day02"
)

//go:embed input/input.txt
var s string

func Sol(in string) int {
}

func Read() string {
	return strings.Trim(s, "")
}


