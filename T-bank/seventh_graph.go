package main

import (
	"fmt"
)

type Graph struct {
	parent []int
}

func newGraph(n int) *Graph {
	p := make([]int, n+1)
	for i := 1; i <= n; i++ {
		p[i] = i
	}
	return &Graph{parent: p}
}

func (d *Graph) find(i int) int {
	if d.parent[i] == i {
		return i
	}
	d.parent[i] = d.find(d.parent[i])
	return d.parent[i]
}

func (d *Graph) union(i, j int) bool {
	rootI := d.find(i)
	rootJ := d.find(j)
	if rootI != rootJ {
		d.parent[rootI] = rootJ
		return true
	}
	return false
}

func main() {
	var n int
	fmt.Scan(&n)
	var q int
	fmt.Scan(&q)
	var gr [10]*Graph
	for k := 1; k <= 9; k++ {
		gr[k] = newGraph(n)
	}
	curWeight := int64(10 * (n - 1))
	addEdge := func(u, v, w int) {
		for k := w; k <= 9; k++ {
			if gr[k].union(u, v) {
				curWeight--
			}
		}
	}
	for i := 0; i < n-1; i++ {
		var a, b, c int
		fmt.Scan(&a, &b, &c)
		addEdge(a, b, c)
	}
	for i := 0; i < q; i++ {
		var u, v, w int
		fmt.Scan(&u, &v, &w)
		addEdge(u, v, w)
		fmt.Println(curWeight)
	}
}
