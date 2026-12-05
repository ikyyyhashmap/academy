package main

import (
	"bufio"
	"fmt"
	"os"
)

// roundHalfUp rounds num/den (non-negative) to places decimals, half up.
func roundHalfUp(num, den int64, places int) string {
	// TODO: integer half-up rounding
	_ = num
	_ = den
	s := "0."
	for i := 0; i < places; i++ {
		s += "0"
	}
	return s
}

func main() {
	in := bufio.NewReader(os.Stdin)
	var W, slo, rto, rpo, n int64
	fmt.Fscan(in, &W, &slo, &rto, &rpo, &n)
	type event struct {
		min int64
		kind string
	}
	events := make([]event, n)
	for i := range events {
		fmt.Fscan(in, &events[i].min, &events[i].kind)
	}

	budgetUnits := W * (10000 - slo)
	var intervals [][2]int64 // [start, end)
	// TODO: build down intervals from DOWN/UP events; an open DOWN runs to W.

	var downtime int64
	for _, iv := range intervals {
		downtime += iv[1] - iv[0]
	}
	exhaustedAt := int64(-1)
	// TODO: absolute minute at which cumulative downtime first reaches the budget

	remaining := "over"
	if downtime*10000 < budgetUnits {
		remaining = roundHalfUp(budgetUnits-downtime*10000, 10000, 1)
	}
	mttr := "0.00"
	if len(intervals) > 0 {
		mttr = roundHalfUp(downtime, int64(len(intervals)), 2)
	}

	out := bufio.NewWriter(os.Stdout)
	defer out.Flush()
	fmt.Fprintf(out, "budget=%s\n", roundHalfUp(budgetUnits, 10000, 1))
	fmt.Fprintf(out, "downtime=%d\n", downtime)
	if exhaustedAt < 0 {
		fmt.Fprintln(out, "exhausted_at=none")
	} else {
		fmt.Fprintf(out, "exhausted_at=%d\n", exhaustedAt)
	}
	fmt.Fprintf(out, "remaining=%s\n", remaining)
	fmt.Fprintf(out, "mttr=%s\n", mttr)
	for i, iv := range intervals {
		fmt.Fprintf(out, "incident %d start=%d end=%d dur=%d\n", i+1, iv[0], iv[1], iv[1]-iv[0])
	}
	// TODO: DR verdict (every incident dur <= RTO and downtime <= RPO)
	fmt.Fprintln(out, "dr=fail")
}
