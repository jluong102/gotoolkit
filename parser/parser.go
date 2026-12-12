package parser

import (
	"encoding/json"
	"io"
	"net/http"
)

// Generic JSON parse from HTTP response
func ParseHTTPJSON[T any](response http.Response) (*T, error) {
	raw, err := io.ReadAll(response.Body)

	if err != nil {
		return nil, err
	}

	return ParseJSON[T](raw)
}

// Generic JSON parse into struct
func ParseJSON[T any](payload []byte) (*T, error) {
	result := new(T)

	if err := json.Unmarshal(payload, result); err != nil {
		return nil, err
	}

	return result, nil
}
