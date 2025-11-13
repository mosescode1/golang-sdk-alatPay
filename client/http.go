package client

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"time"
)

/*
*Parameters:

	ctx context.Context: allows timeout and cancellation of the HTTP request.
	method string: HTTP verb, e.g. "GET", "POST", "PUT".
	path string: endpoint path, e.g. "/virtualAccounts".
	body interface{}: payload to send (struct or map).
	headers map[string]string: any extra headers (like idempotency keys).
	out interface{}: pointer to a struct that will store the decoded JSON response.

* Return:
*	 	Returns error — either a network, JSON, or API-level error.
*/

func (c *Client) doRequest(ctx context.Context, method, path string, body any, headers map[string]string, out any) error {

	if out == nil {
		return ErrResponseRequired
	}

	// default context if not provided
	if ctx == nil {
		ctx = context.Background()
	}

	var buf io.Reader
	if body != nil {
		b, err := json.Marshal(body)
		if err != nil {
			return err
		}
		buf = bytes.NewReader(b)
	}

	req, err := http.NewRequestWithContext(ctx, method, c.baseURL+path, buf)
	if err != nil {
		return err
	}

	req.Header.Set("Ocp-Apim-Subscription-Key", c.secretKey)
	req.Header.Set("Content-Type", "application/json")
	for k, v := range headers {
		req.Header.Set(k, v)
	}

	//retries with exponential backoff for network errors / 502/503/504
	var resp *http.Response
	var attempt int
	var lastErr error
	for attempt = range 4 {
		resp, err = c.httpClient.Do(req)
		if err == nil {
			if resp.StatusCode >= 500 && resp.StatusCode <= 599 {
				lastErr = fmt.Errorf("server error: %d", resp.StatusCode)
			} else {
				lastErr = nil
			}
		} else {
			// network error
			lastErr = err
		}

		if lastErr == nil {
			break
		}
		// simple backoff
		sleep := time.Duration(100*(1<<attempt)) * time.Millisecond
		select {
		case <-time.After(sleep):
			continue
		case <-ctx.Done():
			return ctx.Err()
		}
	}

	if lastErr != nil {
		return lastErr
	}
	defer resp.Body.Close()

	if resp.StatusCode >= 300 {
		// decode error body to return meaningful message
		var errBody map[string]any
		_ = json.NewDecoder(resp.Body).Decode(&errBody)
		return &APIError{StatusCode: resp.StatusCode, Message: fmt.Sprintf("%v", errBody)}
	}

	if out != nil {
		err = json.NewDecoder(resp.Body).Decode(out)
		if err != nil {
			return err
		}
	}

	return nil
}
