package request

import (
	"bytes"
	"errors"
	"io"
	"log"
	"strings"
)

type Request struct {
	RequestLine RequestLine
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

func parseRequestLine(data []byte) (*RequestLine, error) {
	idx := bytes.Index(data, []byte("\r\n"))
	if idx == -1 {
		return nil, errors.New("Cannot find CRLF")
	}

	requestLine, err := parseRequestString(string(data[:idx]))
	if err != nil {

		return nil, err
	}
	return requestLine, nil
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

func RequestFromReader(reader io.Reader) (*Request, error) {
	req, err := io.ReadAll(reader)
	if err != nil {
		log.Fatal("Error reading", err)
		return nil, err
	}

	parsedRequestLine, err := parseRequestLine(req)
	if err != nil {
		return nil, err
	}

	return &Request{
		RequestLine: *parsedRequestLine,
	}, nil
}

func main() {
}
