package client

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"strings"
	"time"

	"library/loans/auth"
	"library/loans/log"
)

var (
	ErrNotFound    = errors.New("resource not found")
	ErrConflict    = errors.New("state conflict")
	ErrUnavailable = errors.New("dependent service unavailable")
)

type LibraryClient struct {
	membersURL, inventoryURL string
	http                     *http.Client
}

func NewLibraryClient(membersURL, inventoryURL string) *LibraryClient {
	return &LibraryClient{
		membersURL:   strings.TrimRight(membersURL, "/"),
		inventoryURL: strings.TrimRight(inventoryURL, "/"),
		http: &http.Client{Timeout: 4 * time.Second, CheckRedirect: func(*http.Request, []*http.Request) error {
			return http.ErrUseLastResponse
		}},
	}
}

func (c *LibraryClient) MemberActive(ctx context.Context, id int64) (bool, error) {
	var member struct{ Status string }
	err := c.request(ctx, http.MethodGet, fmt.Sprintf("%s/members/%d", c.membersURL, id), nil, &member)
	return member.Status == "active", err
}

func (c *LibraryClient) CopyMatchesBook(ctx context.Context, copyID, bookID int64) (bool, error) {
	var copy struct{ BookID int64 }
	err := c.request(ctx, http.MethodGet, c.copyURL(copyID), nil, &copy)
	return copy.BookID == bookID, err
}

func (c *LibraryClient) ChangeCopyStatus(ctx context.Context, id int64, from, to string) error {
	return c.request(ctx, http.MethodPatch, c.copyURL(id),
		map[string]string{"status": to, "expectedStatus": from}, nil)
}

func (c *LibraryClient) copyURL(id int64) string {
	return fmt.Sprintf("%s/copies/%d", c.inventoryURL, id)
}

func (c *LibraryClient) request(ctx context.Context, method, url string, input, output any) error {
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
