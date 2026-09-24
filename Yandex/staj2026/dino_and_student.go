package main

import (
	"bufio"
	"fmt"
	"os"
)

type Point struct {
	r, c int
}

func main_a() {
	in := bufio.NewReader(os.Stdin)
	out := bufio.NewWriter(os.Stdout)
	defer out.Flush()

	var n, m int
	if _, err := fmt.Fscan(in, &n, &m); err != nil {
		return
	}

	grid := make([]string, n)
	totalS := 0
	queue := make([]Point, 0)
	
	dist := make([][]int, n)
	for i := 0; i < n; i++ {
		fmt.Fscan(in, &grid[i])
		dist[i] = make([]int, m)
		for j := 0; j < m; j++ {
			dist[i][j] = -1
			if grid[i][j] == 'D' {
				dist[i][j] = 0
				queue = append(queue, Point{r: i, c: j})
			} else if grid[i][j] == 'S' {
				totalS++
			}
		}
	}

	if totalS == 0 {
		fmt.Fprintln(out, 0)
		return
	}

	dr := []int{-1, 1, 0, 0}
	dc := []int{0, 0, -1, 1}

	reachedS := 0
	maxTime := 0

	head := 0
	for head < len(queue) {
		curr := queue[head]
		head++

		for d := 0; d < 4; d++ {
			nr := curr.r + dr[d]
			nc := curr.c + dc[d]

			if nr >= 0 && nr < n && nc >= 0 && nc < m {
				if grid[nr][nc] == 'S' && dist[nr][nc] == -1 {
					dist[nr][nc] = dist[curr.r][curr.c] + 1
					reachedS++
					if dist[nr][nc] > maxTime {
						maxTime = dist[nr][nc]
					}
					queue = append(queue, Point{r: nr, c: nc})
				}
			}
		}
	}

	if reachedS < totalS {
		fmt.Fprintln(out, -1)
	} else {
		fmt.Fprintln(out, maxTime)
	}
}