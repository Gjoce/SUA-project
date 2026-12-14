package client

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"strings"
	"time"

	"library/reservations/auth"
	"library/reservations/log"
)

var (
	ErrNotFound    = errors.New("resource not found")
	ErrUnavailable = errors.New("dependent service unavailable")
)

type LibraryClient struct {
	catalogURL, inventoryURL string
	http                     *http.Client
}

func NewLibraryClient(catalogURL, inventoryURL string) *LibraryClient {
	return &LibraryClient{
		catalogURL:   strings.TrimRight(catalogURL, "/"),
		inventoryURL: strings.TrimRight(inventoryURL, "/"),
		http: &http.Client{Timeout: 4 * time.Second, CheckRedirect: func(*http.Request, []*http.Request) error {
			return http.ErrUseLastResponse
		}},
	}
}

func (c *LibraryClient) AvailableCopies(ctx context.Context, bookID int64) (int, error) {
	if err := c.get(ctx, fmt.Sprintf("%s/books/%d", c.catalogURL, bookID), nil); err != nil {
		return 0, err
	}
	var result struct{ AvailableCopies int }
	err := c.get(ctx, fmt.Sprintf("%s/books/%d/availability", c.inventoryURL, bookID), &result)
	return result.AvailableCopies, err
}

func (c *LibraryClient) get(ctx context.Context, url string, output any) error {
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, url, nil)
	if err != nil {
		return fmt.Errorf("%w: %v", ErrUnavailable, err)
	}
	auth.ForwardUser(req)
	req.Header.Set(log.CorrelationHeader, log.CorrelationID(ctx))
	res, err := c.http.Do(req)
	if err != nil {
		return fmt.Errorf("%w: %v", ErrUnavailable, err)
	}
	defer res.Body.Close()
	switch res.StatusCode {
	case http.StatusUnauthorized:
		return auth.ErrInvalidToken
	case http.StatusForbidden:
		return auth.ErrForbidden
	case http.StatusNotFound:
		return ErrNotFound
	case http.StatusOK:
		body := io.LimitReader(res.Body, 1<<20)
		if output != nil {
			if err := json.NewDecoder(body).Decode(output); err != nil {
				return fmt.Errorf("%w: invalid response from %s", ErrUnavailable, req.URL.Host)
			}
		} else {
			io.Copy(io.Discard, body)
		}
		return nil
	default:
		return fmt.Errorf("%w: HTTP %d from %s", ErrUnavailable, res.StatusCode, req.URL.Host)
	}
}
