package main

import (
	"fmt"
	"slices"
	"sort"
)

// slices.Sort(слайс элементов, поддерживающих сравнение)
func norm_sort() {
	smallInts := []int8{0, 42, -10, 8}
	slices.Sort(smallInts) // [-10 0 8 42]
}

// func SortFunc[S ~[]E, E any](x S, cmp func(a, b E) int)
// На вход функцию сравнения
func my_sort() {
	smallInts := []int8{0, 42, -10, 8}
	slices.SortFunc(smallInts, func(a, b int8) int {
		// Здесь мы сравниваем сами
		switch {
		case a < b:
			return 1
		case a > b:
			return -1
		default:
			return 0
		}
	})
	// [42 8 0 -10]
}

// /////////////////////////////////////////////////////////////////////
func package_sort() {
	intSlice := []int{4, 5, 2, 1, 3, 9, 7, 8, 6}
	sort.IntsAreSorted(intSlice) // Проверим, отсортирован ли слайс
	sort.Ints(intSlice)          // Сама сортировка
	// [1 2 3 4 5 6 7 8 9]
}

// Пакет сорт поддерживает string, int, float64

//sort.Slice(users, func(i, j int) bool {
//	return users[i].Age < users[j].Age
//})
// Более простая сортировка с условием. В данном случае по возрасту

///////////////////////////////////////////////////////////////////////

type Goods struct {
	Names []string // Название товара
	Boxes []int    // Коробка, в которой лежит товар
}
type Interface interface {
	Len() int
	Less(i, j int) bool
	Swap(i, j int)
}

func (g Goods) Len() int {
	return len(g.Names)
}
func (g Goods) Swap(i, j int) {
	g.Names[i], g.Names[j] = g.Names[j], g.Names[i] // Меняем местами как название товара,
	g.Boxes[i], g.Boxes[j] = g.Boxes[j], g.Boxes[i] // так и коробки, где товар хранится
}
func (g Goods) Less(i, j int) bool {
	return g.Boxes[i] < g.Boxes[j]
}
func good() {
	goods := Goods{
		Names: []string{"phone", "tablet", "earphones"},
		Boxes: []int{3, 1, 2},
	}
	sort.Sort(goods)
	fmt.Println(goods) // {[tablet earphones phone] [1 2 3]}

}
