package client

import (
	"context"
	"fmt"
	"net/http"
	"strings"

	"library/common/httpx"
)

type LibraryClient struct{ catalogURL, inventoryURL string }

func NewLibraryClient(catalogURL, inventoryURL string) *LibraryClient {
	return &LibraryClient{strings.TrimRight(catalogURL, "/"), strings.TrimRight(inventoryURL, "/")}
}

func (c *LibraryClient) AvailableCopies(ctx context.Context, bookID int64) (int, error) {
	if err := httpx.Request(ctx, http.MethodGet, fmt.Sprintf("%s/books/%d", c.catalogURL, bookID), "", nil, nil); err != nil {
		return 0, err
	}
	var result struct{ AvailableCopies int }
	err := httpx.Request(ctx, http.MethodGet, fmt.Sprintf("%s/books/%d/availability", c.inventoryURL, bookID), "", nil, &result)
	return result.AvailableCopies, err
}
