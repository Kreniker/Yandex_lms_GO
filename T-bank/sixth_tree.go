package main

import (
	"fmt"
)

func y() {
	var n int
	fmt.Scan(&n)
	m := 1 << n
	c := make([][]int64, m)
	for i := 0; i < m; i++ {
		c[i] = make([]int64, n+1)
		for j := 1; j <= n; j++ {
			fmt.Scan(&c[i][j])
		}
	}
	winCon := make([]int64, m)
	for k := 1; k <= n; k++ {
		block := 1 << k
		half := 1 << (k - 1)
		nextCon := make([]int64, m)

		for b := 0; b < m; b += block {
			left := b
			right := b + half
			var maxRight int64 = -1
			for j := 0; j < half; j++ {
				idx := right + j
				var prize int64 = 0
				if k-1 >= 1 {
					prize = c[idx][k-1]
				}
				val := winCon[idx] + prize
				if val > maxRight {
					maxRight = val
				}
			}
			var maxLeft int64 = -1
			for j := 0; j < half; j++ {
				idx := left + j
				var prize int64 = 0
				if k-1 >= 1 {
					prize = c[idx][k-1]
				}
				val := winCon[idx] + prize
				if val > maxLeft {
					maxLeft = val
				}
			}
			for j := 0; j < half; j++ {
				idx := left + j
				nextCon[idx] = winCon[idx] + maxRight
			}
			for j := 0; j < half; j++ {
				idx := right + j
				nextCon[idx] = winCon[idx] + maxLeft
			}
		}

		winCon = nextCon
	}

	var ans int64 = 0
	for i := 0; i < m; i++ {
		total := winCon[i] + c[i][n]
		if total > ans {
			ans = total
		}
	}
	fmt.Println(int(ans))
}
