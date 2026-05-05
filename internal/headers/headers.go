package headers

import (
	"bytes"
	"errors"
	"strings"
)

type Headers map[string]string

func NewHeaders() Headers {
	return make(Headers)
}

func (h Headers) Parse(data []byte) (n int, done bool, err error) {
	idx := bytes.Index(data, []byte("\r\n"))
	if idx == -1 {
		return 0, false, errors.New("Not enough data")
	}
	if idx == 0 {
		return len(data), true, nil

	}

	headerStr := string(data)
	parsedBytes := 0

	for {
		headersParts := strings.SplitAfterN(headerStr, "\r\n", 2)
		currentHeaderParts := strings.SplitAfterN(headersParts[0], ":", 2)
		if len(currentHeaderParts) == 1 && currentHeaderParts[0] == "\r\n" {
			return parsedBytes, false, nil
		}
		if len(currentHeaderParts) != 2 {
			return parsedBytes, false, errors.New("Invalid Header - no Key Value parts")
		}

		key, value := currentHeaderParts[0], currentHeaderParts[1]
		if len(key) < 1 {
			return parsedBytes, false, errors.New("Invalid Header - invalid key - empty key")

		}
		if key[0] == ' ' || key[len(key)-1] == ' ' {
			return parsedBytes, false, errors.New("Invalid Header - invalid key - leading and trailing white space not allowed")
		}

		h[strings.Split(key, ":")[0]] = strings.TrimSpace(value)
		parsedBytes += len(key) + len(value)
		headerStr = headersParts[len(headersParts)-1]

	}

}

func main() {

}
