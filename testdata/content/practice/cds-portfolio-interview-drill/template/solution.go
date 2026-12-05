package main

import (
	"bufio"
	"fmt"
	"os"
)

func main() {
	in := bufio.NewReader(os.Stdin)
	var n int
	fmt.Fscan(in, &n)
	ids := make([]string, n)
	status := make([]string, n)
	sup := make([][]string, n)
	reviewed := make([]int, n)
	for i := 0; i < n; i++ {
		fmt.Fscan(in, &ids[i], &status[i])
		var tok string
		fmt.Fscan(in, &tok)
		for tok != ";" {
			sup[i] = append(sup[i], tok)
			fmt.Fscan(in, &tok)
		}
		fmt.Fscan(in, &reviewed[i])
	}
	index := map[string]int{}
	for i, id := range ids {
		index[id] = i
	}

	var findings []string
	// TODO R1..R6 per record in input order

	// TODO graph u -> v (u supersedes v), cycle detection (SCC size > 1 -> "<id> cycle"),
	// then Kahn with a min-heap, replacement before the replaced record.
	out := bufio.NewWriter(os.Stdout)
	defer out.Flush()
	for _, f := range findings {
		fmt.Fprintln(out, f)
	}
	fmt.Fprintln(out, "order=none")
}
