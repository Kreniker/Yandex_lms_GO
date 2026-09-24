package main
import (
	"storage"
	"os"
	"context"
)

type Reader interface {
    Read(p []byte) (n int, err error)
}
/*
p - что записывает
n - сколько байт записано
Read считывает до len(p) байт из источника в заданный байтовый слайс p и
возвращает количество прочитанных байт и ошибку (если она возникла).
Важно проверить возвращаемое значение n, так как оно может быть меньше длины p , если в источнике меньше данных.
Интерфейс Reader используется разными типами пакета io (например, File, Buffer, Net.Conn),
чтобы читать данные из разных источников
*/

func ProcessData(ctx context.Context, fileName string) error {
  // Откроем файл
  file, err := os.Open(fileName)
  // Здесь обрабатываем данные 
}
func ProcessDataGoggleStorage(ctx context.Context, bucket, fileName string) error {
  // Клиент для работы с хранилищем
  client, err := storage.NewClient(ctx)
  if err != nil {
    // TODO: handle error.
  }
  // Откроем файл в Google Cloud Storage
  file, err := client.Bucket(bucket).Object(fileName).NewReader(ctx)
  if err != nil {
    // TODO: handle error.
  }
  // Здесь обрабатываем данные 
}
//////////////////////////////////////////////////////////////////////
func OpenLocalFile(filename string) (*os.File, error){
  // Открываем локальный файл
} 
func OpenGCSFile(
  ctx context.Context, 
  bucket, fileName string,
  ) (*storage.Reader, error){
  // Открываем файл из Google Cloud Storage
}
func OnlyProcessData(ctx context.Context, reader io.Reader) error{
  // Здесь обрабатываем данные 
}

func main_io () {
  readerLocal, err := OpenLocalFile("myfile.txt")
  if err != nil {
      // TODO: handle error.
  }
  err = OnlyProcessData(ctx, readerLocal)
}

//////////////////////////////////////////////////////////////////////
func ProcessData(ctx context.Context, reader io.Reader) error {
    data := make([]byte, 1024) // Создадим буфер для чтения данных в него
    bytesRead, err := reader.Read(data) // Прочитаем данные в буфер
    if err != nil {
        // TODO: handle error.
    }
    // Сколько прочитали байт и сам контент
    fmt.Printf("Прочитано %d байт: %s", bytesRead, string(data[:bytesRead]))
  return nil
}
//Оба возвращают разные типы, но оба реализуют интерфейс io.Reader
//////////////////////////////////////////////////////////////////////
type Writer interface {
    Write(p []byte) (n int, err error)
}
func WriteData(writer io.Writer, data []byte) error{
    bytesWritten, err := writer.Write(data) // Записываем данные
    if err != nil {
       // TODO: handle error.
    }
    fmt.Printf("Записано %d байт", bytesWritten)
}
func WriteInFile() {
	file, err := os.Create("output.txt") // Создаём файл
	if err != nil {
		// TODO: handle error.
	}
	defer file.Close() // Закроем файл после записи
	data := []byte("Hello, World!")
	if err = WriteData(file, data); err != nil { // Запишем данные в файл
		// TODO: handle error.
	}
}
