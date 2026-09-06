package main

import (
	"fmt"
)

func main() {
	var m, n int
	if _, err := fmt.Scan(&n, &m); err != nil {
		return
	}
	matrix := make([][]int, n)
	for i := 0; i < n; i++ {
		matrix[i] = make([]int, m)
		for j := 0; j < m; j++ {
			fmt.Scan(&matrix[i][j])
		}
	}

	ans := 0
	var vals [4]int

	for i := 0; i <= (n-1)/2; i++ {
		for j := 0; j <= (m-1)/2; j++ {
			r1, r2 := i, n-1-i
			c1, c2 := j, m-1-j
			size := 0
			vals[size] = matrix[r1][c1]
			size++
			if r1 != r2 {
				vals[size] = matrix[r2][c1]
				size++
			}
			if c1 != c2 {
				vals[size] = matrix[r1][c2]
				size++
			}
			if r1 != r2 && c1 != c2 {
				vals[size] = matrix[r2][c2]
				size++
			}
			maxFreq := 0
			for k := 0; k < size; k++ {
				freq := 0
				for l := 0; l < size; l++ {
					if vals[k] == vals[l] {
						freq++
					}
				}
				if freq > maxFreq {
					maxFreq = freq
				}
			}
			ans += size - maxFreq
		}
	}

	fmt.Println(ans)
}
