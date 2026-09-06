package main
import (
	"fmt"
	"sort"
)

func w() {
	var n int
	_, err := fmt.Scanln(&n)
	if err != nil {
		return
	}
	a := make([]string, n)
	for i := 0; i < n; i++ {
		fmt.Scan(&a[i])
	}
	count := make(map[string]int)
	maxFreq := 0
	for _, s := range a {
		count[s]++
		if count[s] > maxFreq {
			maxFreq = count[s]
		}
	}
	var result []string
	for str, count := range count {
		if count == maxFreq {
			result = append(result, str)
		}
	}
	sort.Strings(result)
	for _, s := range result {
		fmt.Println(s)
	}
}