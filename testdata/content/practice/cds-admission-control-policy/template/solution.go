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
	// Compile each policy into (kind, image globs, rule pairs); per request, filter policies by kind, then fnmatch image, then any attribute equal to a rule pair.
	// TODO: implement the solution and print the result
	_ = lines
}
