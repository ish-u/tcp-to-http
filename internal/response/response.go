package response

import (
	"asdf/tcp_to_http/internal/headers"
	"fmt"
	"io"
	"strconv"
)

type StatusCode int

const (
	OK                    StatusCode = 200
	BAD_REQUEST           StatusCode = 400
	INTERNAL_SERVER_ERROR StatusCode = 500
)

func WriteStatusLine(w io.Writer, statusCode StatusCode) error {
	switch statusCode {
	case OK:
		{
			w.Write([]byte("HTTP/1.1 200 OK\r\n"))
			return nil

		}
	case BAD_REQUEST:
		{
			w.Write([]byte("HTTP/1.1 400 Bad Request\r\n"))
			return nil
		}
	case INTERNAL_SERVER_ERROR:
		{
			w.Write([]byte("HTTP/1.1 500 Internal Server Error\r\n"))
			return nil
		}
	default:
		{
			w.Write([]byte(""))
			return nil
		}
	}

}

func GetDefaultHeaders(contentLen int) headers.Headers {
	return map[string]string{
		"Content-Length": strconv.Itoa(contentLen),
		"Connection":     "close",
		"Content-Type":   "text/plain",
	}
}

func WriteHeaders(w io.Writer, headers headers.Headers) error {
	for key, val := range headers {
		w.Write([]byte(fmt.Sprintf("%s: %s\r\n", key, val)))
	}
	w.Write([]byte("\r\n"))
	return nil
}
