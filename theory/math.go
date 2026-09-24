package main

import (
	"fmt"
	"math"
	"strconv"
)

func output_math() {
	fmt.Println(math.Pi)             // Число пи: 3.141592653589793
	fmt.Println(math.E)              // Число e: 2.718281828459045
	fmt.Println(math.Sqrt2)          // Значение корня из двух: 1.4142135623730951
	fmt.Println(math.Abs(-1.0))      // Модуль числа: 1
	fmt.Println(math.Min(-1.0, 0.1)) // Минимальное число: -1
	fmt.Println(math.Max(-1.0, 0.1)) // Максимальное число: 0.1
	fmt.Println(math.Sqrt(2.0))      // Корень: 1.4142135623730951
	fmt.Println(math.Sin(3))         // Синус
	fmt.Println(math.Pow(2.0, 3.0))  // Степень: 8
	fmt.Println(math.Ceil(5.3))      // Наименьшее целое, большее или равное числу: 6
	fmt.Println(math.Floor(5.3))     // Наибольшее целое, меньшее или равное числу: 5
	fmt.Println(math.Round(5.5))     // Ближайшее целое число, округляя половину от нуля: 6
}

func Cakes(recipe, available map[string]int) int {
	min := math.Inf(1)
	for key, _ := range recipe {
		if _, ok := available[key]; !ok {
			return 0
		}
	}
	for key, value := range available {
		min = math.Min(min, float64(value)/float64(recipe[key]))
	}
	return int(math.Floor(min))
}


func MaximumSubarraySum(numbers []int) int {
	res, sum := 0, 0
	for i := range numbers {
		sum += numbers[i]
		res = max(res, sum)
		sum = max(sum, 0)
	}
	return res
}



func isCool(num uint64) bool {
  sum := uint64(0)
  s := strconv.FormatUint(num, 10)
  for pos, char := range s {
    a := uint64(char - '0')
    val := uint64(1)
    for i := 0; i < pos + 1; i++ {
        val *= a
    }
    sum += val
    if sum > num {
        return false
    }
  }
  return uint64(sum) == num
}
func SumDigPow(a, b uint64) []uint64 {
  list := make([]uint64, 0)
  for i := a; i <= b; i++ {
    if isCool(i) {
      list = append(list, i)
    }
  }
  return list
}