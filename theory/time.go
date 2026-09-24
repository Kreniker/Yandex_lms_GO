package main

import (
	"fmt"
	"time"
)

func time_func() {
	now := time.Now()
	var inputTime string
	fmt.Scanln(&inputTime) //2024-01-04/13:30:08
	var timeVar, _ = time.Parse("2006-01-02/15:04:05", inputTime)
	fmt.Println(
		fmt.Sprintf("Текущее время %d часов %d минут. Ты точно не забыл про важные дела на сегодня?",
			timeVar.Hour(),
			timeVar.Minute(),
		),
	)

	fmt.Println("1. Время в формате RFC3339:", now.Format(time.RFC3339))
	fmt.Println("2. Полная дата и время:", now.Format("2006-01-02 15:04:05"))
	fmt.Println("3. Краткая дата:", now.Format("2006-01-02"))
	fmt.Println("4. Время в 24-часовом формате:", now.Format("15:04:05"))
	fmt.Println("5. Время в 12-часовом формате с AM/PM:", now.Format("03:04 PM"))
	fmt.Println("6. День недели:", now.Format("Monday"))
	fmt.Println("7. Сокращённый месяц:", now.Format("Jan"))

	//t, err = time.Parse("пример даты", переменная строки)

	timeOfBirth := time.Date(2007, 8, 3, 15, 0, 0, 0, time.UTC) // Время рождения

	diff := now.Sub(timeOfBirth) // Разница между текущим временем и временем рождения
	fmt.Println(timeOfBirth)
	fmt.Println(diff.Hours()) // Вывод разницы в часах
}
