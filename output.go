package main

import "fmt"

func output() {
	var name string
	var room int
	var password int
	var hours float64
	fmt.Println(3/2)
	fmt.Scanln(&name)
	fmt.Scanln(&room)
	fmt.Scanln(&password)
	fmt.Scanln(&hours)
	fmt.Println(
		fmt.Sprintf("Привет, %s! Приглашаю тебя на соревнование по программированию, которое пройдёт, как всегда, в квартире %d. Оно будет длиться примерно %.1f часа. Не забудь секретный пароль для входа: %d.",
			name,
			room,
			hours,
			password,
		),
	)

}
