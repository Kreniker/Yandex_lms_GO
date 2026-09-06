package main
import (
	"io"
	"fmt"
	"strings"
)
func WriteString(s string, w io.Writer) error {
	bytes := []byte(s)
	bytesWritten, err := w.Write(bytes)
	if bytesWritten != len(bytes) {
		fmt.Errorf("no all written")
	}
	if err != nil {
		return err
	}
	return err
}

func ReadString(r io.Reader) (string, error) {
	buf := make([]byte, 1024)
	n, err := r.Read(buf)
	if err == io.EOF {
		return "", nil
	}
	if err != nil {
		return "", err
	}
	return string(buf[:n]), nil
}
///////////////////////////////////////////
type UpperWriter struct {
    UpperString string
}

func (w UpperWriter) Write(p []byte) (n int, err error) {
    str := strings.ToLower(string(p))
		w.UpperString = str
}

func Contains(r io.Reader, seq []byte) (bool, error) {
    data := make([]byte, 1024)
    nr, err := r.Read(data)
    if err != nil {
        return false, err
    }
    for i := 0; i < nr; i++ {
        if string(data[i : i + len(seq)]) == string(seq) {
            return true, nil
        }
    }
		return false, nil
}