package client

import (
	"context"
	"fmt"
	"net/http"
	"strings"

	"library/common/httpx"
)

type LoansClient struct{ baseURL, token string }

func NewLoansClient(baseURL, token string) *LoansClient {
	return &LoansClient{strings.TrimRight(baseURL, "/"), token}
}

func (c *LoansClient) Eligible(ctx context.Context, memberID, bookID int64) (bool, error) {
	var result struct{ Eligible bool }
	url := fmt.Sprintf("%s/internal/loans/eligibility?memberId=%d&bookId=%d", c.baseURL, memberID, bookID)
	err := httpx.Request(ctx, http.MethodGet, url, c.token, nil, &result)
	return result.Eligible, err
}
