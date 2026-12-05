package main

import (
	"bufio"
	"os"
)

func main() {
	sc := bufio.NewScanner(os.Stdin)
	sc.Buffer(make([]byte, 1024*1024), 1024*1024)
	var lines []string
	for sc.Scan() {
		lines = append(lines, sc.Text())
	}
	_ = lines
	// TODO: implement the solution; print the answer with fmt.Fprintln(os.Stdout, ...)
	_ = os.Stdout
}
