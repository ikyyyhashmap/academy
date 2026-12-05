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
	// Group exceptions in a dict keyed by (policy, ns/name), then loop policies sorted, filtering resources by kind and fnmatch of namespace.
	// TODO: implement the solution and print the result
	_ = lines
}
