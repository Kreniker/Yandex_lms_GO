package main

import (
	"fmt"
)

func q() {
	var m, a, b int
	if _, err := fmt.Scan(&m, &a, &b); err != nil {
		return
	}

	ans := (b - a + m) % m
	fmt.Println(ans)
}