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
	// Keep per-artifact state: sets of (env,test) passed, (env,approver) approved, and a boolean list of deployed environments.
	// TODO: implement the solution and print the result
	_ = lines
}
