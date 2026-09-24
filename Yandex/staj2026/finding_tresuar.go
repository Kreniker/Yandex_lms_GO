package main

import (
	"bufio"
	"fmt"
	"os"
	"sort"
)

func main() {
	in := bufio.NewReader(os.Stdin)
	out := bufio.NewWriter(os.Stdout)
	defer out.Flush()

	var n, k int
	if _, err := fmt.Fscan(in, &n, &k); err != nil {
		return
	}

	a := make([]float64, n)
	for i := 0; i < n; i++ {
		fmt.Fscan(in, &a[i])
	}

	sort.Float64s(a)

	suff := make([]float64, n+1)
	for i := n - 1; i >= 0; i-- {
		suff[i] = suff[i+1] + 1.0/a[i]
	}

	maxVal := 0.0

	for r := k + 1; r <= n; r++ {
		a1 := a[n-r]
		s1 := suff[n-r]
		s2 := suff[n-r+1]

		var val float64
		if 2.0/s1 <= a1 {
			val = float64(r-k) * (2.0 / s1)
		} else {
			if r-k == 1 {
				val = a1
			} else {
				c := 1.0 / s2
				val = a1 + float64(r-k-1)*c
			}
		}

		if val > maxVal {
			maxVal = val
		}
	}

	fmt.Fprintf(out, "%.10f\n", maxVal)
}