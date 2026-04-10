package meta

import (
	"context"
	"fmt"
	"net/url"
	"strings"

	"github.com/spideynolove/fbcli/internal/auth"
)

const pagesListFields = "id,name,category,access_token,tasks"

const pageDetailFields = "id,name,category,access_token,tasks,cover,picture,about,emails,phone,website,location"

type PagesResult struct {
	Data []auth.Page `json:"data"`
	Paging *struct {
		Cursors struct {
			Before string `json:"before"`
			After  string `json:"after"`
		} `json:"cursors"`
		Next string `json:"next,omitempty"`
	} `json:"paging,omitempty"`
}

func validatePageID(id string) error {
	if id == "" {
		return fmt.Errorf("invalid page ID: must not be empty")
	}
	if strings.ContainsAny(id, "/?&#") {
		return fmt.Errorf("invalid page ID %q: must not contain /, ?, &, or #", id)
	}
	if strings.Contains(strings.ToLower(id), "%2f") {
		return fmt.Errorf("invalid page ID %q: must not contain encoded slashes", id)
	}
	return nil
}

func (c *Client) GetPages(ctx context.Context, limit int, after string) ([]auth.Page, *PagesResult, error) {
	params := url.Values{
		"fields": {pagesListFields},
	}

	if limit > 0 {
		if limit > 100 {
			limit = 100
		}
		params.Set("limit", fmt.Sprintf("%d", limit))
	}

	if after != "" {
		params.Set("after", after)
	}

	var result PagesResult
	if err := c.Get(ctx, "/me/accounts", params, &result); err != nil {
		return nil, nil, err
	}

	return result.Data, &result, nil
}

func (c *Client) GetPageByID(ctx context.Context, pageID string) (*auth.Page, error) {
	if err := validatePageID(pageID); err != nil {
		return nil, err
	}

	params := url.Values{
		"fields": {pageDetailFields},
	}

	var page auth.Page
	if err := c.Get(ctx, fmt.Sprintf("/%s", url.PathEscape(pageID)), params, &page); err != nil {
		return nil, err
	}

	return &page, nil
}
