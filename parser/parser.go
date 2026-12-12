package parser

import (
	"encoding/json"
	"net/http"
)

// Generic JSON parse from HTTP response
func ParseHTTPJSON[any T](response http.Response) (*T, error) {
	raw, err := io.ReadAll(response.Body)

	if err != nil {
		return nil, err
	}

	return PaseJSON[T](raw)
}

// Generic JSON parse into struct
func ParseJSON[any T](payload []byte) (*T, error) {
	result = new(T)

	if err := json.Unmarshal(payload, result); err != nil {
		return nil, err
	}

	return result, nil
}
