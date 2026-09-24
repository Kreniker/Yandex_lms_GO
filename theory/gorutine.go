package main

import (
	"fmt"
	"time"
)

func doSomething() {
	fmt.Println("Hello, World!")
}

func main_q() {
	go doSomething()
	time.Sleep(1 * time.Second)
}

/*функция doSomething() запускается в горутине, затем вызывается time.Sleep(),
чтобы основная горутина не завершилась до того, как doSomething() завершит свою работу.
Благодаря time.Sleep() программа успевает вывести "Hello, World!" перед тем, как завершится.*/

//Чтобы безопасно передавать информацию между горутинами, есть специальный тип данных — канал

func main_w() {
	ch := make(chan int)

	go func() {
		ch <- 123 // отправляем значение в канал
	}()

	val := <-ch      // получаем значение из канала
	fmt.Println(val) // выводит 123
}

