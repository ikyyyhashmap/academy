package main

import (
	"os"
	"strings"
)

func main() {
	data, _ := os.ReadFile("/dev/stdin")
	lines := strings.Split(string(data), "\n")
	_ = lines
	// TODO: parse input and implement the solution
}
