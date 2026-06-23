package main

import "testing"

func TestSomething(t *testing.T) {
	// ...
}

//название файла ***_test.go

func TestConcurrentFunctionality(t *testing.T) {
	t.Run("Increment", testIncrement)
	t.Run("Decrement", testDecrement)
}

func testIncrement(t *testing.T) {
	// тело теста инкрементации...
}

func testDecrement(t *testing.T) {
	// тело теста декрементации...
}

// go test
// go test -v (подробнее)
// go clean -cache (очистка кэша)
// go test -v -count=3 (тест несколь раз)
// go test -v -run=TestPrintHello (Запускает только тесты, которые начинаются с TestPrintHello)
// go test -v ./... (запускать тесты во всех пакетах внутри текущего модуля, то есть подпапки тоже)
// go test -cover (Выводит дополнительно процент тестового покрытия)

func Sum(got []int) int {
	var r int;
	for _, c := range got {
		r += c
	}
	return r
}
func TestSum(t *testing.T) {
        // набор тестов
        cases := []struct {
            // имя теста
            name string
            // значения на вход тестируемой функции
            values []int
            // желаемый результат
            want int
        }{
            // тестовые данные № 1
            {
                name: "positive values",
                values: []int{1, 2, 3},
                want: 6,
            },
            // тестовые данные № 2
            {
                name: "mixed values",
                values: []int{-1, 2, -3},
                want: -2,
            },
        }
        // перебор всех тестов
        for _, tc := range cases {
            tc := tc
            // запуск отдельного теста
            t.Run(tc.name, func(t *testing.T) {
                // тестируем функцию Sum
                got := Sum(tc.values)
                // проверим полученное значение
                if got != tc.want {
                        t.Errorf("Sum(%v) = %v; want %v", tc.values, got, tc.want)
                }
            })
        }
}


func Length(a int) string {
	switch {
	case a < 0:
		return "negative"
	case a == 0:
		return "zero"
	case a < 10:
		return "short"
	case a < 100:
		return "long"
	}
	return "very long"
}
type Test struct {
	in  int
	out string
}
var tests = []Test{
	{-1, "negative"},
	{5, "short"},
}
func TestLength(t *testing.T) {
	for i, test := range tests {
		size := Length(test.in)
		if size != test.out {
			t.Errorf("#%d: Size(%d)=%s; want %s", i, test.in, size, test.out)
		}
	}
}
// покрытие 50 процентов

//dlv debug имя_файла.go
//Отладка
/*
break — установить точку останова
continue — продолжить выполнение программы
next — выполнить следующую инструкцию
step — выполнить шаг внутрь функции
print — вывести значение переменной
stack — просмотреть стек вызовов
quit — выйти из режима отладки
*/