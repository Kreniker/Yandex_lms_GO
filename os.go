package main

import (
	"bufio"
	"os"
	"fmt"
)

func hui() {
	data, err := os.ReadFile("literature.txt")
	//Может быть долго

	f, err := os.Open("literature.txt")
	buffer := make([]byte, 100) // Будем считывать файл в этот слайс
	_, err = f.Read(buffer)     // Читаем часть файла
	//////////////////////////////////////////////////
	f, err = os.Open("literature.txt")
	fileScanner := bufio.NewScanner(f) //NewScanner возвращает специальный сканер для чтения построчно
	for fileScanner.Scan() {           // Сканер перемещается к следующему токену, то есть к следующей части текста до символа новой строки
		//process(fileScanner.Text()) // Функция для обработки строки с литературой — например, здесь можно попросить YaGPT дать пересказ произведения
		fileScanner.Text()
	}
	/////////////////////////////////////////////
	var offset int64 = 1024    //смещение
	f.Seek(offset, 0) // Сместимся от начала файла (0),
	buffer = make([]byte, 100)
	n, err := f.Read(buffer) // Прочитаем в buffer с позиции 1024
	////////////////////////////////////////////
	err = f.Close()
	f, err = os.Open("movie.mkv") // Откроем файл
	defer f.Close() // Закроем файл в конце

	f, err = os.Create("path/myfile.txt")
	defer func() {
		errClose := f.Close() // Не забываем закрыть и проверить на ошибку — при записи файла это важно
	}()
	// Здесь файл будет читаться
	///////////////////////////////////////////
	err = os.WriteFile("path/text.txt", []byte("Hello!"), 0666)
	//Если файла на пути нет, то он создастся
//////////////////////////////////////////////////////////////////////////////////////
	n, err = f.WriteString("hello") // n — сколько байтов записали
	//если нам нужно дописать данные в уже существующий файл
	f, err = os.OpenFile(filename, os.O_APPEND | os.O_WRONLY, 0600)
  //Флаг os.O_APPEND указывает, что файл открывается в режиме добавления
//////////////////////////////////////////////////////////////////////////////////////

	stdinScanner := bufio.NewScanner(os.Stdin)
	for stdinScanner.Scan() {
		fmt.Println("Got: ", stdinScanner.Text())
	}
}
