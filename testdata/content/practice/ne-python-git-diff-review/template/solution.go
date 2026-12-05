package main

import (
	"bufio"
	"fmt"
	"os"
	"strings"
)

func solve(lines []string) string {
	// TODO: implement the solution
	return ""
}

func main() {
	sc := bufio.NewScanner(os.Stdin)
	sc.Buffer(make([]byte, 1<<20), 1<<20)
	var lines []string
	for sc.Scan() {
		lines = append(lines, strings.TrimRight(sc.Text(), "\r"))
	}
	fmt.Println(solve(lines))
}
