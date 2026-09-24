package main

import (
	"context"
	"fmt"
	"sync"
	"time"
	"net/http"
)

func processSourceData(ctx context.Context) error {
	// получаем данные в цикле
	for {
		select {
		// раз в секунду получаем новые данные
		case <-time.After(time.Second):
			// здесь может быть код полsучения очередной порции данных
			fmt.Println("process data bit by bit...")
		// проверим контекст на отмену
		case <-ctx.Done():
			fmt.Println("processSourceData was canceled")
			return nil
		}
	}
}

func readSource(ctx context.Context) error {
	// имитируем долгую работу функции
	time.Sleep(3 * time.Second)
	// допустим, возникла ошибка в процессе
	return fmt.Errorf("some error in readSource")
}

func main_c() {
	ctx := context.Background()
	// ожидаем завершения горутин
	wg := sync.WaitGroup{}
	wg.Add(2)
	go func() {
		defer wg.Done()
		// запускаем функцию обработки данных
		if err := processSourceData(ctx); err != nil {
			fmt.Printf("processSourceData(ctx): %s", err)
		}
	}()
	go func() {
		defer wg.Done()
		// запускаем функцию чтения данных
		if err := readSource(ctx); err != nil {
			fmt.Printf("readSource(ctx): %s", err)
		}
	}()
	// ждём завершения
	wg.Wait()
}
//после того, как возникла ошибка в функции readSource,
//processSourceData продолжит ждать новые данные и никогда не завершится

func main_c_2() {
	ctx := context.Background()
  ctxWithCancel, cancelCtx := context.WithCancel(ctx)
  defer cancelCtx()
  wg := sync.WaitGroup{}
  wg.Add(2)
  go func() {
    defer wg.Done()
    if err := processSourceData(ctxWithCancel); err != nil {
      fmt.Printf("processSourceData(ctxWithCancel): %s", err)
    }
  }()
  go func() {
    defer wg.Done()
    if err := readSource(ctxWithCancel); err != nil {
      // при ошибке в функции чтения подадим сигнал через контекст
      cancelCtx()
      fmt.Printf("readSource(ctxWithCancel): %s", err)
    }
  }()
  wg.Wait()
}

////////////////////////////////////////////////////////////////
func ProcessRequest(userID string) {
  // сохраним значение в контексте
  ctx := context.WithValue(context.Background(), "userID", userID)
  // функция обработки
  HandleResponse(ctx)
}
// здесь контекст уже содержит userID
func HandleResponse(ctx context.Context) {
  fmt.Printf("handling response for (%v)", ctx.Value("userID"))
}

func example_value_ctx() {
	ctx := context.Background()
	// сохраним значение myValue по ключу myKey
	ctx = context.WithValue(ctx, "myKey", "myValue")
	fmt.Printf("my value is %s\n", ctx.Value("myKey")) // my value is myValue
	// сохраним значение anotherValue по ключу myKey
	anotherCtx := context.WithValue(ctx, "myKey", "anotherValue")
	fmt.Printf("my value is %s\n", anotherCtx.Value("myKey"))// my value is anotherValue

	type userID string
	id, ok := ctx.Value("userID").(userID)
	if !ok{
		// другой тип объекта
	}
	fmt.Println(id)
}

/*
В API пакета context в Go есть функции и типы данных, которые позволяют управлять контекстом запроса. Вот они:

context.Background() — создаёт пустой базовый контекст для всех запросов.
context.WithTimeout(parent, timeout) — создаёт новый (дочерний) контекст на основе родительского и времени ожидания. Если запрос не завершится в указанное время (например 2s, 100ms, 1h), контекст будет отменён.
context.WithValue(parent, key, value) — создаёт новый контекст на основе родительского и добавляет значение, которое связано с указанным ключом.
context.Value(key) — возвращает значение, которое связано с указанным ключом.
*/


func main_timeout() {
    // создаём контекст с таймаутом в 5 секунд
    ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
    defer cancel()

    // создаём клиент
    client := &http.Client{}

    // создаём запрос
    req, err := http.NewRequest("GET", "http://ya.ru", nil)
    if err != nil {
        fmt.Println(err)
        return
    }

    // отправляем запрос с контекстом
    resp, err := client.Do(req.WithContext(ctx))
    if err != nil {
        fmt.Println(err)
        return
    }
    // в этом примере мы не собираемся читать тело ответа
    defer resp.Body.Close()

    // обрабатываем ответ
    fmt.Println(resp.StatusCode)
}