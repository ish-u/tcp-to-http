package request

import (
	"bytes"
	"errors"
	"fmt"
	"io"
	"strconv"
	"strings"

	"asdf/tcp_to_http/internal/headers"
)

type RequestState int

const (
	INITIALIZED     RequestState = 0
	PARSING_HEADERS RequestState = 1
	PARSING_BODY    RequestState = 2
	DONE            RequestState = 3
)

type Request struct {
	RequestLine RequestLine
	State       RequestState
	Headers     headers.Headers
	Body        []byte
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
	idx := bytes.Index(data, []byte("\r\n"))
	if idx == -1 {
		return 0, nil, nil
	}

	requestLine, err := parseRequestString(string(data[:idx]))
	if err != nil {
		return 0, nil, err
	}
	return idx + 2, requestLine, nil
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
	totalBytesParsed := 0
	for r.State != DONE {
		n, err := r.parseSingle(data[totalBytesParsed:])
		if err != nil {
			return 0, err
		}
		if n == 0 {
			break
		}
		totalBytesParsed += n

	}
	return totalBytesParsed, nil
}

func (r *Request) parseSingle(data []byte) (int, error) {
	if r.State == INITIALIZED {
		n, requestLine, err := parseRequestLine(data)
		if err != nil {
			return 0, err
		}

		if n > 0 {
			r.State = PARSING_HEADERS
			r.RequestLine = *requestLine
		}

		return n, nil
	} else if r.State == PARSING_HEADERS {
		n, done, err := r.Headers.Parse(data)
		if err != nil {
			return 0, err
		}

		if done {
			r.State = PARSING_BODY
		}
		return n, nil
	} else if r.State == PARSING_BODY {
		contentLengthHeaderValue := r.Headers.Get("Content-Length")
		if len(contentLengthHeaderValue) == 0 {
			r.State = DONE
			return 0, nil
		}

		contentLength, err := strconv.ParseInt(contentLengthHeaderValue, 10, 64)
		if err != nil {
			return 0, errors.New("Invalid Content Length type")
		}

		r.Body = append(r.Body, data...)

		if len(r.Body) > int(contentLength) {
			return 0, errors.New("Content Length large than specified")
		}
		if len(r.Body) == int(contentLength) {
			r.State = DONE
		}

		return len(data), nil

	}

	return 0, errors.New("Invalid State")
}

func RequestFromReader(reader io.Reader) (*Request, error) {
	bufSize := 8
	buf := make([]byte, bufSize, bufSize)
	readIndex := 0

	request := &Request{
		State:   INITIALIZED,
		Headers: headers.NewHeaders(),
	}

	for request.State != DONE {
		// fmt.Printf("Req - %+v\n", request)
		if readIndex >= len(buf) {
			newBuf := make([]byte, len(buf)*2)
			copy(newBuf, buf)
			buf = newBuf
		}
		n, err := reader.Read(buf[readIndex:])
		if err != nil {
			if err == io.EOF {
				request.State = DONE
				readIndex = len(buf)

				contentLengthHeaderValue := request.Headers.Get("Content-Length")
				if len(contentLengthHeaderValue) > 0 {
					contentLength, err := strconv.ParseInt(contentLengthHeaderValue, 10, 64)
					if err != nil {
						return nil, errors.New(("Invalid Content Length value type"))
					}
					if contentLength != int64(len(request.Body)) {
						return nil, errors.New("Invalid Content Length - content shorter than specified")
					}
				}
				break
			}
			return nil, err
		}
		readIndex += n

		parsedBytes, err := request.parse(buf[:readIndex])
		if err != nil {
			return nil, err
		}
		copy(buf, buf[parsedBytes:])
		readIndex -= parsedBytes
	}

	fmt.Printf("Request line:\n")
	fmt.Printf("- Method: %s\n", request.RequestLine.Method)
	fmt.Printf("- Target: %s\n", request.RequestLine.RequestTarget)
	fmt.Printf("- Version: %s\n", request.RequestLine.HttpVersion)
	fmt.Printf("Headers:\n")
	for key, value := range request.Headers {
		fmt.Printf("- %s: %s\n", key, value)
	}
	fmt.Printf("Body:\n")
	fmt.Printf("%s\n", string(request.Body))

	return request, nil

}
