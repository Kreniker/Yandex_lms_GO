package main

import (
	"fmt"
)

func q() {
	var n int
	_, err := fmt.Scanln(&n)
	if err != nil {
		return
	}
	a := make([]int, n)
	sum := 0
	for i := 0; i < n; i++ {
		fmt.Scan(&a[i])
		sum += a[i]
	}
	if sum%(n-1) != 0 {
		fmt.Println("NO")
		return
	}
	target := sum / (n - 1)
	count := 0
	for _, val := range a {
		if val == target {
			count++
		}
	}
	if count == n-2 {
		fmt.Println("YES")
	} else {
		fmt.Println("NO")
	}
}
