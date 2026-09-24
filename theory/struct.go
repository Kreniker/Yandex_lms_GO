package main

import "fmt"

//Объявление структуры
type Student struct {
	name string
	age  int
}
//Объявление метода
func (s Student) printData() {
	fmt.Printf("Name: %s, Age: %d\n", s.name, s.age)
}
//student1 := Student{name: "Misha", age: 18}


type MyInterface interface {
		Method1(arg1 int, arg2 string) int
		Method2(arg1 int) string
}
type MyStruct struct {
    // ...
}
func (s MyStruct) Method1(arg1 int, arg2 string) int {
    // ...
}
func (s MyStruct) Method2(arg1 int) string {
    // ...
}
//Структура реализует интерфейс, если реализует все его методы

var obj MyInterface = MyStruct{} 
//Так мы будем использовать объект типа MyStruct через интерфейс MyInterface.
// Это позволит нам не обращать внимание на то, как конкретно реализован объект, работать с ним через набор методов


func SomeFunction(arg interface{}) {
    // ...
}//SomeFunction сможет принимать значения любого типа, которые затем можно будет обработать внутри неё.
//Можно создать слайс []interface{} и добавить в него значения разных типов


//Синтаксис оператора type assertion
value, ok := x.(T) // T — какой-то тип, здесь неважно, какой 
//В этом примере у переменной x — тип interface{}, и мы хотим проверить, что у значения, которое она хранит, тип T.
// Если это так, оператор type assertion возвращает значение типа T и значение true.
// Если у значения другой тип, оператор возвращает нулевое значение типа T и значение false.

func PrintType(x interface{}) {
    switch x.(type) {
    case string:
        fmt.Println("string")
    case int:
        fmt.Println("int")
    case bool:
        fmt.Println("bool")
    default:
        fmt.Println("unknown")
    }
}

func NewPerson(name, middleName string) (*Person, error) {
	if name == "" {
		return nil, fmt.Errorf("имя не может быть пустым")
	}

	if middleName == "" {
		middleName = "Отчество отсутствует"
	}

	return &Person{Name: name, MiddleName: middleName, Age: 40}, nil
}