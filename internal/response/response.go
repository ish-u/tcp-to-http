package response

import (
	"asdf/tcp_to_http/internal/headers"
	"fmt"
	"io"
)

type Writer struct {
	io io.Writer
}

func NewWriter(w io.Writer) *Writer {
	return &Writer{io: w}
}

func (w *Writer) WriteStatusLine(statusCode StatusCode) error {
	switch statusCode {
	case OK:
		{
			_, err := w.io.Write([]byte("HTTP/1.1 200 OK\r\n"))
			return err

		}
	case BAD_REQUEST:
		{
			_, err := w.io.Write([]byte("HTTP/1.1 400 Bad Request\r\n"))
			return err
		}
	case INTERNAL_SERVER_ERROR:
		{
			_, err := w.io.Write([]byte("HTTP/1.1 500 Internal Server Error\r\n"))
			return err
		}
	default:
		{
			_, err := w.io.Write([]byte(""))
			return err
		}
	}
}
func (w *Writer) WriteHeaders(headers headers.Headers) error {
	for key, val := range headers {
		_, err := w.io.Write([]byte(fmt.Sprintf("%s: %s\r\n", key, val)))
		if err != nil {
			return err
		}
	}
	_, err := w.io.Write([]byte("\r\n"))
	return err
}

func (w *Writer) WriteBody(p []byte) (int, error) {
	n, err := w.io.Write(p)
	return n, err
}

type StatusCode int

const (
	OK                    StatusCode = 200
	BAD_REQUEST           StatusCode = 400
	INTERNAL_SERVER_ERROR StatusCode = 500
)
