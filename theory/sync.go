package main

import (
	"fmt"
	"math/rand"
	"os"
	"os/signal"
	"sync"
	"time"
)

/*
WaitGroup предоставляет три проассоциированные функции:

	Wait — программа блокируется, пока значение счётчика положительное
	Add — увеличивает количество счётчика на n (если передать отрицательное число, счётчик уменьшается)
	Done — уменьшает счётчик на 1 (тождественно вызову Add(-1), так эта функция и имплементирована в стандартной библиотеке)
*/
type SafeSlice struct {
	results []int
	mx      *sync.Mutex
}

func random() int {
	const max int = 100
	return rand.Intn(max)
}
func New() *SafeSlice {
	return &SafeSlice{
		mx:      &sync.Mutex{},
		results: []int{},
	}
}

// добавляем к слайсу элемент item
func (s *SafeSlice) Append(item int) {
	// вызван Lock, поэтому только одна горутина за раз может получить доступ к слайсу
	s.mx.Lock()
	defer s.mx.Unlock()
	s.results = append(s.results, item)
}

// /////////////////////////////////////////////////////////////////////
// /////////////////////////////////////////////////////////////////////
// ВАЖНОЕ ВАЖНОЕ ВАЖНОЕ ВАЖНОЕ ВАЖНОЕ ВАЖНОЕ ВАЖНОЕ ВАЖНОЕ ВАЖНОЕ ВАЖНОЕ
func wg() {
	safeSlice := New()
	wg := &sync.WaitGroup{}
	size := 10
	wg.Add(size)
	for i := 0; i < size; i++ {

		go func() {
			// удаляем один элемент из группы
			defer wg.Done()
			safeSlice.Append(random())
		}()

	}
	// ждём выполнения всех горутин группы (пока счётчик не станет равным 0)
	wg.Wait()
}

/////////////////////////////////////////////////////////////////////

func once() {
	// создаём экземпляр Once
	var once sync.Once
	wg := &sync.WaitGroup{}
	// функция, которая имитирует инициализацию ресурсов
	initializeResources := func() {
		time.Sleep(time.Second)
		fmt.Println("Only once initialize something")
	}
	for i := 0; i < 10; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			// в каждой горутине вызываем функцию Do
			once.Do(initializeResources)
		}()
	}
	wg.Wait()
}

/*
Стандартная библиотека предоставляет нам объект sync.Cond.
Конструктор его принимает в качестве аргумента Locker — мы будем использовать объект Mutex:
*/
func cond() {
	Cond := sync.NewCond(&sync.Mutex{})
	Cond.L.Lock()
	defer Cond.L.Unlock()
	Cond.Wait()
}

/*
Signal() — отправляет сигнал одной горутине
Broadcast() — отправляет сигнал всем горутинам
Wait() — ожидает сигнал
*/

// Ждёт сигнала
func listen(name string, data map[string]string, c *sync.Cond) {
	c.L.Lock()
	c.Wait()

	fmt.Printf("[%s] %s\n", name, data["key"])

	c.L.Unlock()
}

func broadcast(name string, data map[string]string, c *sync.Cond) {
	time.Sleep(time.Second)

	c.L.Lock()

	data["key"] = "value"

	fmt.Printf("[%s] данные получены\n", name)

	// отправляем сигнал слушателям
	c.Broadcast()
	c.L.Unlock()
}

// Вызов cond.Wait обязательно нужно вызывать до вызова cond.Broadcast, иначе слушатели повиснут навсегда.s

func main_sync() {
	data := map[string]string{}

	cond := sync.NewCond(&sync.Mutex{})

	go listen("слушатель 1", data, cond)
	go listen("слушатель 2", data, cond)

	go broadcast("источник", data, cond)

	ch := make(chan os.Signal, 1)
	signal.Notify(ch, os.Interrupt)
	<-ch
}
