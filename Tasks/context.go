package main

import (
	"bytes"
	"context"
	"errors"
	"io"
	"net/http"
	"time"
)

func Contains(ctx context.Context, r io.Reader, seq []byte) (bool, error) {
	var tail []byte
	for {
		buf := make([]byte, 1024)
		if err := ctx.Err(); err != nil {
			return false, err
		}
		n, err := r.Read(buf)
		if err != nil && err != io.EOF {
			return false, err
		}
		data := append(tail, buf[:n]...)
		if bytes.Contains(data, seq) {
			return true, nil
		}
		tail = buf[n-len(seq)+1 : n]
		if err == io.EOF {
			return false, nil
		}
	}
}

type APIResponse struct {
	URL        string // запрошенный URL
	Data       string // тело ответа
	StatusCode int    // код ответа
	Err        error  // ошибка, если возникла
}

func fetchAPI(ctx context.Context, url string, timeout time.Duration) *APIResponse {
	contx, cancel := context.WithTimeout(ctx, timeout)
	defer cancel()
	req, err := http.NewRequestWithContext(contx, "GET", url, nil)
	if err != nil {
		return &APIResponse{
			URL:        url,
			Data:       "",
			StatusCode: 0,
			Err:        err,
		}
	}
	resp, err := http.DefaultClient.Do(req)
	if err != nil {
		if errors.Is(contx.Err(), context.DeadlineExceeded) {
			return &APIResponse{
				URL:        url,
				Data:       "",
				StatusCode: 0,
				Err:        context.DeadlineExceeded,
			}
		}
		return &APIResponse{
			URL:        url,
			Data:       "",
			StatusCode: 0,
			Err:        err,
		}
	}
	defer resp.Body.Close()
	body, err := io.ReadAll(resp.Body)
	if err != nil {
		if errors.Is(contx.Err(), context.DeadlineExceeded) {
			return &APIResponse{
				URL:        url,
				Data:       "",
				StatusCode: 0,
				Err:        context.DeadlineExceeded,
			}
		}
		return &APIResponse{
			URL:        url,
			Data:       "",
			StatusCode: 0,
			Err:        err,
		}
	}
	return &APIResponse{
		URL:        url,
		Data:       string(body),
		StatusCode: resp.StatusCode,
		Err:        nil,
	}
}

func FetchAPI(ctx context.Context, urls []string, timeout time.Duration) []*APIResponse {
	result := make([]*APIResponse, len(urls))
	for i, url := range urls {
		result[i] = fetchAPI(ctx, url, timeout)
	}
	return result
}

func StartServer(maxTimeout time.Duration) {
	mux := http.NewServeMux()

	// Обработчик для получения данных с внешнего сервера
	readSourceHandler := http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		// Создаем HTTP-запрос к localhost:8081, связывая его с контекстом входящего запроса
		req, err := http.NewRequestWithContext(r.Context(), http.MethodGet, "http://localhost:8081/provideData", nil)
		if err != nil {
			http.Error(w, err.Error(), http.StatusInternalServerError)
			return
		}

		// Выполняем запрос
		resp, err := http.DefaultClient.Do(req)
		if err != nil {
			// В случае отмены по таймауту или ошибки сети прекращаем работу
			return
		}
		defer resp.Body.Close()

		// Читаем тело ответа
		body, err := io.ReadAll(resp.Body)
		if err != nil {
			return
		}

		// Возвращаем полученные данные клиенту
		w.Write(body)
	})

	// Оборачиваем обработчик в http.TimeoutHandler
	timeoutHandler := http.TimeoutHandler(readSourceHandler, maxTimeout, "Service Unavailable")

	// Регистрируем маршрут /readSource
	mux.Handle("/readSource", timeoutHandler)

	// Запускаем веб-сервер на порту 8080
	http.ListenAndServe("localhost:8080", mux)
}
