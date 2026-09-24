
package main

import (
    "fmt"
  "io"
  "net/http"
)

func main_http_client() {
    req, err := http.NewRequest(http.MethodGet, "https://ya.ru", nil)
    if err != nil {
        fmt.Println(err.Error())
        return
    }

    client := &http.Client{} //новый клиент
    resp, err := client.Do(req) //http-запрос
    if err != nil {
        fmt.Println(err.Error())
        return
    }
  // читаем тело ответа
  body, err := io.ReadAll(resp.Body) //нужен для прочтения запроса	
  if err != nil {
      fmt.Println(err)
      return
  }

  // выводим тело ответа на экран
  fmt.Println(string(body))
}


func main_http_server() {

 http.HandleFunc("/", func(w http.ResponseWriter, r *http.Request) {
  fmt.Fprintf(w, "Hello World!")
 })

 http.ListenAndServe(":8080", nil)
}

