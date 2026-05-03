package request

import (
	"bytes"
	"errors"
	"fmt"
	"io"
	"strings"
)

type RequestState int

const (
	INITIALIZED RequestState = 0
	DONE        RequestState = 1
)

type Request struct {
	RequestLine RequestLine
	State       RequestState
}

type RequestLine struct {
	HttpVersion   string
	RequestTarget string
	Method        string
}

var VALID_METHOD_MAP = map[string]bool{
	"GET":     true,
	"POST":    true,
	"PATCH":   true,
	"PUT":     true,
	"DELETE":  true,
	"CONNECT": true,
	"OPTIONS": true,
	"TRACE":   true,
}

func parseRequestLine(data []byte) (int, *RequestLine, error) {
	fmt.Printf("PARSE REQUEST LINE : %s\n", string(data))
	idx := bytes.Index(data, []byte("\r\n"))
	if idx == -1 {
		return 0, nil, nil
	}

	requestLine, err := parseRequestString(string(data[:idx]))
	if err != nil {
		return idx, nil, err
	}
	return idx, requestLine, nil
}

func parseRequestString(rl string) (*RequestLine, error) {
	requestLineParts := strings.Split(rl, " ")
	if len(requestLineParts) != 3 {
		return nil, errors.New("Invalid request line")
	}

	method := requestLineParts[0]
	if !VALID_METHOD_MAP[method] {
		return nil, errors.New("Invalid method")

	}

	requestTarget := requestLineParts[1]
	if strings.Contains(requestTarget, " ") {
		return nil, errors.New("Invalid request target - spaces not allowed")

	}

	httpParts := strings.Split(requestLineParts[2], "/")
	if len(httpParts) != 2 {
		return nil, errors.New("Invalid request line")
	}
	if httpParts[0] != "HTTP" {
		return nil, errors.New("Invalid Protocol - expected HTTP")
	}
	httpVersion := httpParts[1]
	if httpVersion != "1.1" {
		return nil, errors.New("Invalid HTTP version")
	}

	return &RequestLine{
		HttpVersion:   httpVersion,
		RequestTarget: requestTarget,
		Method:        method,
	}, nil

}

func (r *Request) parse(data []byte) (int, error) {
	if r.State != INITIALIZED {
		return 1, errors.New("Invalid State")
	}

	n, requestLine, err := parseRequestLine(data)
	if err != nil {
		return 1, err
	}

	if n > 0 {
		r.State = DONE
		r.RequestLine = *requestLine
	}

	return n, nil

}

func RequestFromReader(reader io.Reader) (*Request, error) {
	bufSize := 8
	buf := make([]byte, bufSize, bufSize)
	readIndex := 0

	request := &Request{
		State: INITIALIZED,
	}

	for request.State != DONE {
		if readIndex >= len(buf) {
			newBuf := make([]byte, len(buf)+bufSize, len(buf)+bufSize)
			copy(newBuf, buf)
			buf = newBuf
		}
		n, err := reader.Read(buf[readIndex:])
		if err != nil {
			if err == io.EOF {
				request.State = DONE
				readIndex = len(buf)
				break
			}
			return nil, errors.New("Error Parsing")
		}
		readIndex += n

		parsedBytes, err := request.parse(buf)
		if err != nil {
			return nil, errors.New("Error Parsing")
		}
		if parsedBytes > 0 {
			newBuf := make([]byte, readIndex-parsedBytes, readIndex-parsedBytes)
			buf = newBuf
			readIndex -= parsedBytes

		}

	}

	return request, nil

}

func main() {
}
