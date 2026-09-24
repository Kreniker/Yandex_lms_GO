package main

import (
	"bufio"
	"fmt"
	"os"
	"sort"
)

type Decoration struct {
	w, h int64
}

type MaxHeap []int64

func (h *MaxHeap) Push(val int64) {
	*h = append(*h, val)
	h.up(len(*h) - 1)
}

func (h *MaxHeap) Pop() int64 {
	n := len(*h)
	top := (*h)[0]
	(*h)[0] = (*h)[n-1]
	*h = (*h)[:n-1]
	if len(*h) > 0 {
		h.down(0)
	}
	return top
}

func (h MaxHeap) up(i int) {
	for i > 0 {
		p := (i - 1) / 2
		if h[p] >= h[i] {
			break
		}
		h[p], h[i] = h[i], h[p]
		i = p
	}
}

func (h MaxHeap) down(i int) {
	n := len(h)
	for {
		left := 2*i + 1
		if left >= n {
			break
		}
		largest := left
		right := left + 1
		if right < n && h[right] > h[left] {
			largest = right
		}
		if h[i] >= h[largest] {
			break
		}
		h[i], h[largest] = h[largest], h[i]
		i = largest
	}
}

type FastScanner struct {
	reader *bufio.Reader
}

func NewFastScanner() *FastScanner {
	return &FastScanner{reader: bufio.NewReaderSize(os.Stdin, 1<<20)}
}

func (fs *FastScanner) NextInt() (int, bool) {
	var val int
	b, err := fs.reader.ReadByte()
	for err == nil && b <= ' ' {
		b, err = fs.reader.ReadByte()
	}
	if err != nil {
		return 0, false
	}
	for err == nil && b >= '0' && b <= '9' {
		val = val*10 + int(b-'0')
		b, err = fs.reader.ReadByte()
	}
	return val, true
}

func main_c() {
	scanner := NewFastScanner()
	out := bufio.NewWriter(os.Stdout)
	defer out.Flush()

	n, ok1 := scanner.NextInt()
	k, ok2 := scanner.NextInt()

	if !ok1 || !ok2 || n < 1 || n > 1000000 || k < 1 || k > n {
		fmt.Fprintln(out, -2)
		return
	}

	decorations := make([]Decoration, n)
	for i := 0; i < n; i++ {
		w, _ := scanner.NextInt()
		h, _ := scanner.NextInt()
		decorations[i] = Decoration{w: int64(w), h: int64(h)}
	}

	sort.Slice(decorations, func(i, j int) bool {
		return decorations[i].h < decorations[j].h
	})

	hp := make(MaxHeap, 0, k+1)
	var sumW int64 = 0
	var minArea int64 = -1

	for _, d := range decorations {
		hp.Push(d.w)
		sumW += d.w

		if len(hp) > k {
			maxW := hp.Pop()
			sumW -= maxW
		}

		if len(hp) == k {
			area := d.h * sumW
			if minArea == -1 || area < minArea {
				minArea = area
			}
		}
	}

	fmt.Fprintln(out, minArea)
}
