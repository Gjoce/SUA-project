package httpx

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"time"
)

var (
	ErrNotFound     = errors.New("resource not found")
	ErrConflict     = errors.New("state conflict")
	ErrInvalid      = errors.New("invalid request")
	ErrUnavailable  = errors.New("dependent service unavailable")
	ErrForbidden    = errors.New("access forbidden")
	ErrUnauthorized = errors.New("invalid service token")
)

var client = &http.Client{Timeout: 4 * time.Second}

func Request(ctx context.Context, method, url, token string, input, output any) error {
	var body io.Reader
	if input != nil {
		data, err := json.Marshal(input)
		if err != nil {
			return err
		}
		body = bytes.NewReader(data)
	}
	req, err := http.NewRequestWithContext(ctx, method, url, body)
	if err != nil {
		return fmt.Errorf("%w: %v", ErrUnavailable, err)
	}
	if input != nil {
		req.Header.Set("Content-Type", "application/json")
	}
	if token != "" {
		req.Header.Set("X-Service-Token", token)
	}
	res, err := client.Do(req)
	if err != nil {
		return fmt.Errorf("%w: %v", ErrUnavailable, err)
	}
	defer res.Body.Close()
	switch res.StatusCode {
	case http.StatusNotFound:
		return ErrNotFound
	case http.StatusConflict:
		return ErrConflict
	}
	if res.StatusCode < 200 || res.StatusCode >= 300 {
		return fmt.Errorf("%w: HTTP %d from %s", ErrUnavailable, res.StatusCode, req.URL.Host)
	}
	if output != nil {
		if err := json.NewDecoder(io.LimitReader(res.Body, 1<<20)).Decode(output); err != nil {
			return fmt.Errorf("%w: invalid response from %s", ErrUnavailable, req.URL.Host)
		}
	} else {
		io.Copy(io.Discard, io.LimitReader(res.Body, 1<<20))
	}
	return nil
}
