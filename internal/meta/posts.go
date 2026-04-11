package meta

import (
	"context"
	"fmt"
	"net/url"
	"strings"
)

const postsListFields = "id,message,created_time,updated_time,permalink_url,is_published,scheduled_publish_time,attachments,reactions.summary(true),comments.summary(true),shares,from"

func validatePostID(id string) error {
	if id == "" {
		return fmt.Errorf("invalid post ID: must not be empty")
	}
	if strings.ContainsAny(id, "/?&#") {
		return fmt.Errorf("invalid post ID %q: must not contain /, ?, &, or #", id)
	}
	if strings.Contains(strings.ToLower(id), "%2f") {
		return fmt.Errorf("invalid post ID %q: must not contain encoded slashes", id)
	}
	return nil
}

func (c *Client) CreatePost(ctx context.Context, pageID string, message string) (*Post, error) {
	if err := validatePostID(pageID); err != nil {
		return nil, err
	}

	var post Post
	if err := c.Post(ctx, fmt.Sprintf("/%s/feed", url.PathEscape(pageID)), map[string]string{"message": message}, &post); err != nil {
		return nil, err
	}
	return &post, nil
}

func (c *Client) SchedulePost(ctx context.Context, pageID string, message string, publishTime int64) (*Post, error) {
	if err := validatePostID(pageID); err != nil {
		return nil, err
	}

	var post Post
	if err := c.Post(ctx, fmt.Sprintf("/%s/feed", url.PathEscape(pageID)), map[string]interface{}{
		"message":                message,
		"published":              false,
		"scheduled_publish_time": publishTime,
	}, &post); err != nil {
		return nil, err
	}
	return &post, nil
}

func (c *Client) GetPosts(ctx context.Context, pageID string, limit int, after string) ([]Post, *PostsResult, error) {
	if err := validatePostID(pageID); err != nil {
		return nil, nil, err
	}

	params := url.Values{
		"fields": {postsListFields},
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

	var result PostsResult
	if err := c.Get(ctx, fmt.Sprintf("/%s/feed", url.PathEscape(pageID)), params, &result); err != nil {
		return nil, nil, err
	}

	return result.Data, &result, nil
}

func (c *Client) GetPost(ctx context.Context, postID string) (*Post, error) {
	if err := validatePostID(postID); err != nil {
		return nil, err
	}

	params := url.Values{
		"fields": {postsListFields},
	}

	var post Post
	if err := c.Get(ctx, fmt.Sprintf("/%s", url.PathEscape(postID)), params, &post); err != nil {
		return nil, err
	}
	return &post, nil
}

func (c *Client) UpdatePost(ctx context.Context, postID string, message string) error {
	if err := validatePostID(postID); err != nil {
		return err
	}

	var result struct {
		Success bool `json:"success"`
	}
	return c.Post(ctx, fmt.Sprintf("/%s", url.PathEscape(postID)), map[string]string{"message": message}, &result)
}

func (c *Client) DeletePost(ctx context.Context, postID string) error {
	if err := validatePostID(postID); err != nil {
		return err
	}

	var result struct {
		Success bool `json:"success"`
	}
	return c.Delete(ctx, fmt.Sprintf("/%s", url.PathEscape(postID)), &result)
}
