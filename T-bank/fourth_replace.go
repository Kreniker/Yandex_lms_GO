package main

import (
	"fmt"
)

func r() {
	var n int
	fmt.Scan(&n)
	var k int
	fmt.Scan(&k)
	low := 1
	high := n
	result := make([]int, 0)
	for low <= high {
		rem := high - low
		if rem == 0 {
			result = append(result, low)
			break
		}
		if k >= rem {
			result = append(result, high)
			k -= rem
			high -= 1
		} else {
			val := low + k
			result = append(result, val)
			for i := low; i < val; i++ {
				result = append(result, i)
			}
			for i := val + 1; i <= high; i++ {
				result = append(result, i)
			}
			break
		}
	}
	first := true
	for _, s := range result {
		if !first {
			fmt.Print(" ")
		}
		fmt.Print(s)
		first = false
	}
	fmt.Printf("\n")
}
