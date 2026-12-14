package client

import (
	"context"
	"fmt"
	"net/http"
	"strings"
	"time"

	"library/inventory/log"
)

type CatalogClient struct {
	baseURL string
	http    *http.Client
}

func NewCatalogClient(baseURL string) *CatalogClient {
	return &CatalogClient{
		baseURL: strings.TrimRight(baseURL, "/"),
		http:    &http.Client{Timeout: 3 * time.Second},
	}
}

func (c *CatalogClient) BookExists(ctx context.Context, bookID int64) (bool, error) {
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, fmt.Sprintf("%s/books/%d", c.baseURL, bookID), nil)
	if err != nil {
		return false, err
	}
	req.Header.Set(log.CorrelationHeader, log.CorrelationID(ctx))

	res, err := c.http.Do(req)
	if err != nil {
		return false, err
	}
	defer res.Body.Close()

	switch res.StatusCode {
	case http.StatusOK:
		return true, nil
	case http.StatusNotFound:
		return false, nil
	default:
		return false, fmt.Errorf("catalog responded %s", res.Status)
	}
}
