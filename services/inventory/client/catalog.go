package client

import (
	"fmt"
	"net/http"
	"strings"
	"time"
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

func (c *CatalogClient) BookExists(bookID int64) (bool, error) {
	res, err := c.http.Get(fmt.Sprintf("%s/books/%d", c.baseURL, bookID))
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
