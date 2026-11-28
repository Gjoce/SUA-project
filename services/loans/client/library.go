package client

import (
	"context"
	"fmt"
	"net/http"
	"strings"

	"library/common/httpx"
)

type LibraryClient struct {
	membersURL, inventoryURL string
}

func NewLibraryClient(membersURL, inventoryURL string) *LibraryClient {
	return &LibraryClient{strings.TrimRight(membersURL, "/"), strings.TrimRight(inventoryURL, "/")}
}

func (c *LibraryClient) MemberActive(ctx context.Context, id int64) (bool, error) {
	var member struct{ Status string }
	err := httpx.Request(ctx, http.MethodGet, fmt.Sprintf("%s/members/%d", c.membersURL, id), "", nil, &member)
	return member.Status == "active", err
}

func (c *LibraryClient) CopyMatchesBook(ctx context.Context, copyID, bookID int64) (bool, error) {
	var copy struct{ BookID int64 }
	err := httpx.Request(ctx, http.MethodGet, c.copyURL(copyID), "", nil, &copy)
	return copy.BookID == bookID, err
}

func (c *LibraryClient) ChangeCopyStatus(ctx context.Context, id int64, from, to string) error {
	return httpx.Request(ctx, http.MethodPatch, c.copyURL(id), "",
		map[string]string{"status": to, "expectedStatus": from}, nil)
}

func (c *LibraryClient) copyURL(id int64) string {
	return fmt.Sprintf("%s/copies/%d", c.inventoryURL, id)
}
