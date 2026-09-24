package main

import (
	"fmt"
	"math"
)

func containsDuplicate(nums []int) bool {
	set := make(map[int]bool)
	for _, num := range nums {
		if _, ok := set[num]; ok { // Если такой ключ уже есть, переходим к return
			return true
		}
		set[num] = true
	}
	return false
}

// ключ — число из списка, а значение — количество его повторений
func countOccurrences(nums []int) map[int]int {
	occurrences := make(map[int]int)

	for _, num := range nums {
		occurrences[num]++
	}

	return occurrences
}

// принимает идентификатор студента и мапу студентов и возвращает имя студента, если он найден, и сообщение об ошибке, если студента с таким ID нет:
func findStudentByID(id int, students map[int]string) (string, error) {
	name, found := students[id]
	if !found {
		return "", fmt.Errorf("студент с ID %d не найден", id)
	}

	return name, nil
}

//var m map[keyType]valueType
//var m map[string]int
//m := make(map[string]int)
//m := map[keyType]valueType{
//	key1: value1,
//	key2: value2,
//	// ...
//}

//res, ok := m[key] // Получим значение, а в переменную ok — булевый ответ, есть ли такой ключ в массиве
//delete(map, key)

//for key, value := range map {}

func Score(dice [5]int) int {
	m := make(map[int]int)
	for _, num := range dice {
		m[num]++
	}
	res := 0
	for num, count := range m {
		if num > 1 && num <= 6 {
			res += num * 100 * int(math.Floor(float64(count/3)))
		} else if num == 1 {
			res += (count%3)*100 + num*1000*int(math.Floor(float64(count/3)))
		}
		if num == 5 {
			res += (count % 3) * 50
		}
	}
	return res
}


func IsValidWalk(walk []rune) bool {
  if (len(walk) != 10) {
    return false
  }
  m := make(map[rune]int)
  for _, char := range walk {
    m[char]++
  }
  return (m['e'] == m['w']) && (m['s'] == m['n'])
}