package client

import (
	"errors"
	"fmt"
)

var (
	ErrResponseRequired = errors.New("out parameter required")
)

// Error represents an error returned by the API.
type APIError struct {
	StatusCode int    `json:"statusCode"`
	Message    string `json:"message"`
}

func (e *APIError) Error() string {
	return fmt.Sprintf("%d: %s", e.StatusCode, e.Message)
}
