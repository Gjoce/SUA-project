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

	"library/reviews/auth"
	"library/reviews/log"
)

var ErrUnavailable = errors.New("dependent service unavailable")

type LoansClient struct {
	baseURL string
	http    *http.Client
}

func NewLoansClient(baseURL string) *LoansClient {
	return &LoansClient{
		baseURL: strings.TrimRight(baseURL, "/"),
		http: &http.Client{Timeout: 4 * time.Second, CheckRedirect: func(*http.Request, []*http.Request) error {
			return http.ErrUseLastResponse
		}},
	}
}

func (c *LoansClient) Eligible(ctx context.Context, memberID, bookID int64) (bool, error) {
	url := fmt.Sprintf("%s/internal/loans/eligibility?memberId=%d&bookId=%d", c.baseURL, memberID, bookID)
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, url, nil)
	if err != nil {
		return false, fmt.Errorf("%w: %v", ErrUnavailable, err)
	}
	auth.ForwardUser(req)
	req.Header.Set(log.CorrelationHeader, log.CorrelationID(ctx))
	res, err := c.http.Do(req)
	if err != nil {
		return false, fmt.Errorf("%w: %v", ErrUnavailable, err)
	}
	defer res.Body.Close()
	switch res.StatusCode {
	case http.StatusOK:
	case http.StatusUnauthorized:
		return false, auth.ErrInvalidToken
	case http.StatusForbidden:
		return false, auth.ErrForbidden
	default:
		return false, fmt.Errorf("%w: Loans returned HTTP %d", ErrUnavailable, res.StatusCode)
	}
	var result struct{ Eligible bool }
	if err := json.NewDecoder(io.LimitReader(res.Body, 1<<20)).Decode(&result); err != nil {
		return false, fmt.Errorf("%w: invalid eligibility response", ErrUnavailable)
	}
	return result.Eligible, nil
}
