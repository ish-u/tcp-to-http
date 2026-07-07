package headers

import (
	"bytes"
	"errors"
	"regexp"
	"strings"
)

type Headers map[string]string

func NewHeaders() Headers {
	return make(Headers)
}

func (h Headers) Parse(data []byte) (n int, done bool, err error) {
	idx := bytes.Index(data, []byte("\r\n"))
	if idx == -1 {
		return 0, false, nil
	}
	if idx == 0 {
		return 2, true, nil

	}

	headerStr := string(data)

	headersParts := strings.SplitAfterN(headerStr, "\r\n", 2)
	currentHeaderParts := strings.SplitAfterN(headersParts[0], ":", 2)
	if len(currentHeaderParts) == 1 {
		return 0, false, nil
	}
	if len(currentHeaderParts) != 2 {
		return 0, false, errors.New("Invalid Header - no Key Value parts")
	}

	key, value := currentHeaderParts[0], currentHeaderParts[1]
	if len(key) < 1 {
		return 0, false, errors.New("Invalid Header - invalid key - empty key")

	}
	if key[0] == ' ' || key[len(key)-1] == ' ' {
		return 0, false, errors.New("Invalid Header - invalid key - leading and trailing white space not allowed")
	}

	key = strings.Split(key, ":")[0]

	re := regexp.MustCompile(`^[A-Za-z0-9!#$%&'*+\-.\^_` + "`" + `|~]+$`)
	if !re.MatchString(key) {
		return 0, false, errors.New("Invalid Header - invalid key - contains invalid characters")
	}
	key = strings.ToLower(key)

	if val, ok := h[key]; ok {
		h[key] = val + ", " + strings.TrimSpace(value)
	} else {
		h[key] = strings.TrimSpace(value)

	}
	return idx + 2, false, nil

}

func (h Headers) Get(key string) string {
	key = strings.ToLower(key)
	if val, ok := h[key]; ok {
		return val
	} else {
		return ""
	}

}

func (h Headers) Set(key string, newVal string) {
	key = strings.ToLower(key)
	h[key] = newVal
}

func main() {

}
