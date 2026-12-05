package main

import (
	"bufio"
	"fmt"
	"os"
	"sort"
)

type quota struct{ c, m, p, uc, um, up int64 }

func main() {
	in := bufio.NewReader(os.Stdin)
	out := bufio.NewWriter(os.Stdout)
	defer out.Flush()

	var q int
	fmt.Fscan(in, &q)
	quotas := map[string]*quota{}
	for i := 0; i < q; i++ {
		var t string
		x := &quota{}
		fmt.Fscan(in, &t, &x.c, &x.m, &x.p)
		quotas[t] = x
	}
	var s int
	fmt.Fscan(in, &s)
	secrets := map[string]string{}
	for i := 0; i < s; i++ {
		var n, sc string
		fmt.Fscan(in, &n, &sc)
		secrets[n] = sc
	}
	var w int
	fmt.Fscan(in, &w)
	for i := 0; i < w; i++ {
		var name, tenant, image, secret string
		var cpu, mem, reps int64
		var hostnet, priv int
		fmt.Fscan(in, &name, &tenant, &cpu, &mem, &reps, &image, &secret, &hostnet, &priv)
		var reasons []string
		// TODO policies 1-7 (image-tag, resources, host-network, privileged,
		// secret-missing, secret-scope, tenant-unknown)
		if len(reasons) > 0 {
			fmt.Fprintf(out, "%s DENY %s\n", name, join(reasons))
			continue
		}
		// TODO quota check and totals update
		fmt.Fprintf(out, "%s ALLOW\n", name)
	}
	names := make([]string, 0, len(quotas))
	for t := range quotas {
		names = append(names, t)
	}
	sort.Strings(names)
	for _, t := range names {
		x := quotas[t]
		fmt.Fprintf(out, "tenant %s cpu=%d/%d mem=%d/%d pods=%d/%d\n", t, x.uc, x.c, x.um, x.m, x.up, x.p)
	}
}

func join(parts []string) string {
	s := ""
	for i, p := range parts {
		if i > 0 {
			s += ","
		}
		s += p
	}
	return s
}
