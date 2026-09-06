package main

import (
	"fmt"
)

func e() {
	var n int
	_, err := fmt.Scan(&n)
	if err != nil {
		return
	}
	var t int
	_, err = fmt.Scan(&t)
	if err != nil {
		return
	}
	row := make([]int, n)
	col := make([]int, n)
	mainD := 0
	antiD := 0
	for i := 1; i <= t; i++ {
		var val int
		fmt.Scan(&val)
		val--
		r := val / n
		c := val % n
		row[r]++
		col[c]++
		if r == c {
			mainD++
		}
		if r+c == n-1 {
			antiD++
		}
		if row[r] == n || col[c] == n || mainD == n || antiD == n {
			fmt.Println(i)
			return
		}
	}
	fmt.Println("-1")
}
