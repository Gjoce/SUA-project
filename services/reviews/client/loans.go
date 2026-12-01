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
)

var ErrUnavailable = errors.New("dependent service unavailable")

type LoansClient struct {
	baseURL, token string
	http           *http.Client
}

func NewLoansClient(baseURL, token string) *LoansClient {
	return &LoansClient{
		baseURL: strings.TrimRight(baseURL, "/"),
		token:   token,
		http:    &http.Client{Timeout: 4 * time.Second},
	}
}

func (c *LoansClient) Eligible(ctx context.Context, memberID, bookID int64) (bool, error) {
	url := fmt.Sprintf("%s/internal/loans/eligibility?memberId=%d&bookId=%d", c.baseURL, memberID, bookID)
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, url, nil)
	if err != nil {
		return false, fmt.Errorf("%w: %v", ErrUnavailable, err)
	}
	req.Header.Set("X-Service-Token", c.token)
	res, err := c.http.Do(req)
	if err != nil {
		return false, fmt.Errorf("%w: %v", ErrUnavailable, err)
	}
	defer res.Body.Close()
	if res.StatusCode != http.StatusOK {
		return false, fmt.Errorf("%w: Loans returned HTTP %d", ErrUnavailable, res.StatusCode)
	}
	var result struct{ Eligible bool }
	if err := json.NewDecoder(io.LimitReader(res.Body, 1<<20)).Decode(&result); err != nil {
		return false, fmt.Errorf("%w: invalid eligibility response", ErrUnavailable)
	}
	return result.Eligible, nil
}
