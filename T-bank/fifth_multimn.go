package main

import (
	"fmt"
	"sort"
)

func t() {
	var n int
	fmt.Scan(&n)
	var k int
	fmt.Scan(&k)
	a := make([]int, n)
	for i := 0; i < n; i++ {
		fmt.Scan(&a[i])
	}
	multimn := make([]int, 0, (n * (n - 1)) / 2)
	for i := 0 ; i < n - 1; i++ {
		for j := i + 1 ; j < n; j++ {
			multimn = append(multimn, a[i]*a[j])
		}
	}
	sort.Ints(multimn)
	fmt.Println(multimn)
	fmt.Println(multimn[k - 1])
}