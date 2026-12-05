package main

import (
	"bufio"
	"os"
	"strings"
)

func main() {
	sc := bufio.NewScanner(os.Stdin)
	sc.Buffer(make([]byte, 1<<20), 1<<20)
	var lines []string
	for sc.Scan() {
		if strings.TrimSpace(sc.Text()) != "" {
			lines = append(lines, sc.Text())
		}
	}
	// Scan events once keeping current ic/ops/sev/mitigated state and a violations list, then compute update gaps in a second pass.
	// TODO: implement the solution and print the result
	_ = lines
}
