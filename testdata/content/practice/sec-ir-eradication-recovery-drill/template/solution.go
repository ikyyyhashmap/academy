package main

import (
	"bufio"
	"os"
)

func main() {
	var lines []string
	sc := bufio.NewScanner(os.Stdin)
	sc.Buffer(make([]byte, 1024*1024), 1024*1024)
	for sc.Scan() {
		lines = append(lines, sc.Text())
	}
	_ = lines
	// TODO: parse `lines` and print the answer.
}
