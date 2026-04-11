package meta_test

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/spideynolove/fbcli/internal/meta"
)

func newTestPostsClient(handler http.HandlerFunc) *meta.Client {
	srv := httptest.NewServer(handler)
	return meta.NewClient("test-token", meta.WithBaseURL(srv.URL), meta.WithRetryCount(0))
}

func TestCreatePost(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Method != "POST" {
			t.Errorf("expected POST, got %s", r.Method)
		}
		if r.URL.Path != "/page123/feed" {
			t.Errorf("expected path /page123/feed, got %s", r.URL.Path)
		}
		w.Header().Set("Content-Type", "application/json")
		json.NewEncoder(w).Encode(map[string]interface{}{
			"id":           "post_456",
			"message":      "Hello world",
			"created_time": "2026-04-11T10:00:00+0000",
		})
	}))
	defer srv.Close()

	client := meta.NewClient("test-token", meta.WithBaseURL(srv.URL), meta.WithRetryCount(0))

	post, err := client.CreatePost(context.Background(), "page123", "Hello world")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if post == nil {
		t.Fatal("expected non-nil post")
	}
	if post.ID != "post_456" {
		t.Errorf("expected ID 'post_456', got %q", post.ID)
	}
	if post.Message != "Hello world" {
		t.Errorf("expected Message 'Hello world', got %q", post.Message)
	}
}

func TestSchedulePost(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Method != "POST" {
			t.Errorf("expected POST, got %s", r.Method)
		}
		if r.URL.Path != "/page123/feed" {
			t.Errorf("expected path /page123/feed, got %s", r.URL.Path)
		}
		w.Header().Set("Content-Type", "application/json")
		json.NewEncoder(w).Encode(map[string]interface{}{
			"id":           "post_789",
			"message":      "Scheduled post",
			"is_published": false,
		})
	}))
	defer srv.Close()

	client := meta.NewClient("test-token", meta.WithBaseURL(srv.URL), meta.WithRetryCount(0))

	post, err := client.SchedulePost(context.Background(), "page123", "Scheduled post", 1712851200)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if post == nil {
		t.Fatal("expected non-nil post")
	}
	if post.ID != "post_789" {
		t.Errorf("expected ID 'post_789', got %q", post.ID)
	}
}

func TestGetPosts(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Method != "GET" {
			t.Errorf("expected GET, got %s", r.Method)
		}
		if r.URL.Path != "/page123/feed" {
			t.Errorf("expected path /page123/feed, got %s", r.URL.Path)
		}
		if r.URL.Query().Get("fields") == "" {
			t.Error("expected fields parameter")
		}
		w.Header().Set("Content-Type", "application/json")
		json.NewEncoder(w).Encode(map[string]interface{}{
			"data": []map[string]interface{}{
				{
					"id":           "post_1",
					"message":      "First post",
					"created_time": "2026-04-11T10:00:00+0000",
				},
				{
					"id":           "post_2",
					"message":      "Second post",
					"created_time": "2026-04-11T11:00:00+0000",
				},
			},
			"paging": map[string]interface{}{
				"cursors": map[string]string{
					"before": "cursor_before",
					"after":  "cursor_after",
				},
				"next": "/page123/feed?after=cursor_after",
			},
		})
	}))
	defer srv.Close()

	client := meta.NewClient("test-token", meta.WithBaseURL(srv.URL), meta.WithRetryCount(0))

	posts, result, err := client.GetPosts(context.Background(), "page123", 0, "")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if len(posts) != 2 {
		t.Fatalf("expected 2 posts, got %d", len(posts))
	}
	if posts[0].ID != "post_1" {
		t.Errorf("expected first post ID 'post_1', got %q", posts[0].ID)
	}
	if posts[1].ID != "post_2" {
		t.Errorf("expected second post ID 'post_2', got %q", posts[1].ID)
	}
	if result == nil {
		t.Fatal("expected non-nil result")
	}
	if result.Paging == nil {
		t.Fatal("expected non-nil paging")
	}
	if result.Paging.Cursors.After != "cursor_after" {
		t.Errorf("expected after cursor 'cursor_after', got %q", result.Paging.Cursors.After)
	}
}

func TestGetPostsPagination(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		after := r.URL.Query().Get("after")
		w.Header().Set("Content-Type", "application/json")
		if after == "" {
			json.NewEncoder(w).Encode(map[string]interface{}{
				"data": []map[string]interface{}{
					{"id": "post_1", "message": "Page 1"},
				},
				"paging": map[string]interface{}{
					"cursors": map[string]string{
						"before": "b1",
						"after":  "a1",
					},
					"next": "/page123/feed?after=a1",
				},
			})
			return
		}
		json.NewEncoder(w).Encode(map[string]interface{}{
			"data": []map[string]interface{}{
				{"id": "post_2", "message": "Page 2"},
			},
			"paging": map[string]interface{}{
				"cursors": map[string]string{
					"before": "b2",
					"after":  "a2",
				},
			},
		})
	}))
	defer srv.Close()

	client := meta.NewClient("test-token", meta.WithBaseURL(srv.URL), meta.WithRetryCount(0))

	posts, result, err := client.GetPosts(context.Background(), "page123", 0, "")
	if err != nil {
		t.Fatalf("unexpected error on first call: %v", err)
	}
	if len(posts) != 1 {
		t.Fatalf("expected 1 post on first call, got %d", len(posts))
	}
	if result == nil || result.Paging == nil {
		t.Fatal("expected paging on first call")
	}

	posts2, _, err := client.GetPosts(context.Background(), "page123", 0, result.Paging.Cursors.After)
	if err != nil {
		t.Fatalf("unexpected error on second call: %v", err)
	}
	if len(posts2) != 1 {
		t.Fatalf("expected 1 post on second call, got %d", len(posts2))
	}
	if posts2[0].ID != "post_2" {
		t.Errorf("expected second page post ID 'post_2', got %q", posts2[0].ID)
	}
}

func TestGetPost(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Method != "GET" {
			t.Errorf("expected GET, got %s", r.Method)
		}
		if r.URL.Path != "/post_456" {
			t.Errorf("expected path /post_456, got %s", r.URL.Path)
		}
		if r.URL.Query().Get("fields") == "" {
			t.Error("expected fields parameter")
		}
		w.Header().Set("Content-Type", "application/json")
		json.NewEncoder(w).Encode(map[string]interface{}{
			"id":             "post_456",
			"message":        "Full post content",
			"created_time":   "2026-04-11T10:00:00+0000",
			"updated_time":   "2026-04-11T11:00:00+0000",
			"permalink_url":  "https://facebook.com/post_456",
			"is_published":   true,
			"comments_count": 5,
			"shares_count":   10,
			"from": map[string]interface{}{
				"id":   "user123",
				"name": "Test User",
			},
		})
	}))
	defer srv.Close()

	client := meta.NewClient("test-token", meta.WithBaseURL(srv.URL), meta.WithRetryCount(0))

	post, err := client.GetPost(context.Background(), "post_456")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if post == nil {
		t.Fatal("expected non-nil post")
	}
	if post.ID != "post_456" {
		t.Errorf("expected ID 'post_456', got %q", post.ID)
	}
	if post.Message != "Full post content" {
		t.Errorf("expected Message 'Full post content', got %q", post.Message)
	}
	if post.PermalinkURL != "https://facebook.com/post_456" {
		t.Errorf("expected PermalinkURL 'https://facebook.com/post_456', got %q", post.PermalinkURL)
	}
	if !post.IsPublished {
		t.Errorf("expected IsPublished true, got false")
	}
	if post.CommentsCount != 5 {
		t.Errorf("expected CommentsCount 5, got %d", post.CommentsCount)
	}
	if post.SharesCount != 10 {
		t.Errorf("expected SharesCount 10, got %d", post.SharesCount)
	}
	if post.From == nil {
		t.Fatal("expected From to be non-nil")
	}
	if post.From.ID != "user123" {
		t.Errorf("expected From.ID 'user123', got %q", post.From.ID)
	}
	if post.From.Name != "Test User" {
		t.Errorf("expected From.Name 'Test User', got %q", post.From.Name)
	}
}

func TestUpdatePost(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Method != "POST" {
			t.Errorf("expected POST, got %s", r.Method)
		}
		if r.URL.Path != "/post_456" {
			t.Errorf("expected path /post_456, got %s", r.URL.Path)
		}
		w.Header().Set("Content-Type", "application/json")
		json.NewEncoder(w).Encode(map[string]interface{}{
			"success": true,
		})
	}))
	defer srv.Close()

	client := meta.NewClient("test-token", meta.WithBaseURL(srv.URL), meta.WithRetryCount(0))

	err := client.UpdatePost(context.Background(), "post_456", "Updated message")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
}

func TestDeletePost(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Method != "DELETE" {
			t.Errorf("expected DELETE, got %s", r.Method)
		}
		if r.URL.Path != "/post_456" {
			t.Errorf("expected path /post_456, got %s", r.URL.Path)
		}
		w.Header().Set("Content-Type", "application/json")
		json.NewEncoder(w).Encode(map[string]interface{}{
			"success": true,
		})
	}))
	defer srv.Close()

	client := meta.NewClient("test-token", meta.WithBaseURL(srv.URL), meta.WithRetryCount(0))

	err := client.DeletePost(context.Background(), "post_456")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
}

func TestCreatePost_Error(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(403)
		json.NewEncoder(w).Encode(map[string]interface{}{
			"error": map[string]interface{}{
				"message": "Insufficient permission",
				"type":    "OAuthException",
				"code":    200,
			},
		})
	}))
	defer srv.Close()

	client := meta.NewClient("test-token", meta.WithBaseURL(srv.URL), meta.WithRetryCount(0))

	_, err := client.CreatePost(context.Background(), "page123", "test")
	if err == nil {
		t.Fatal("expected error, got nil")
	}
	cliErr, ok := err.(*meta.CLIError)
	if !ok {
		t.Fatalf("expected *CLIError, got %T: %v", err, err)
	}
	if cliErr.Code != 200 {
		t.Errorf("expected code 200, got %d", cliErr.Code)
	}
}

func TestGetPosts_EmptyResult(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		json.NewEncoder(w).Encode(map[string]interface{}{
			"data": []interface{}{},
		})
	}))
	defer srv.Close()

	client := meta.NewClient("test-token", meta.WithBaseURL(srv.URL), meta.WithRetryCount(0))

	posts, _, err := client.GetPosts(context.Background(), "page123", 0, "")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if len(posts) != 0 {
		t.Errorf("expected 0 posts, got %d", len(posts))
	}
}

func TestValidatePostID_BlocksPathTraversal(t *testing.T) {
	client := meta.NewClient("test-token", meta.WithRetryCount(0))

	_, err := client.GetPost(context.Background(), "../me")
	if err == nil {
		t.Fatal("expected error for path traversal postID, got nil")
	}
	if !contains(err.Error(), "invalid post ID") {
		t.Errorf("expected 'invalid post ID' error, got %q", err.Error())
	}
}

func TestValidatePostID_BlocksQueryInjection(t *testing.T) {
	client := meta.NewClient("test-token", meta.WithRetryCount(0))

	_, err := client.GetPost(context.Background(), "123?access_token=stolen")
	if err == nil {
		t.Fatal("expected error for query injection postID, got nil")
	}
	if !contains(err.Error(), "invalid post ID") {
		t.Errorf("expected 'invalid post ID' error, got %q", err.Error())
	}
}

func TestValidatePostID_BlocksPathInjection(t *testing.T) {
	client := meta.NewClient("test-token", meta.WithRetryCount(0))

	_, err := client.GetPost(context.Background(), "123/permissions")
	if err == nil {
		t.Fatal("expected error for path injection postID, got nil")
	}
	if !contains(err.Error(), "invalid post ID") {
		t.Errorf("expected 'invalid post ID' error, got %q", err.Error())
	}
}

func TestValidatePostID_BlocksFragmentInjection(t *testing.T) {
	client := meta.NewClient("test-token", meta.WithRetryCount(0))

	_, err := client.GetPost(context.Background(), "123#fragment")
	if err == nil {
		t.Fatal("expected error for fragment injection postID, got nil")
	}
	if !contains(err.Error(), "invalid post ID") {
		t.Errorf("expected 'invalid post ID' error, got %q", err.Error())
	}
}

func TestValidatePostID_BlocksEncodedSlash(t *testing.T) {
	client := meta.NewClient("test-token", meta.WithRetryCount(0))

	_, err := client.GetPost(context.Background(), "123%2Fpermissions")
	if err == nil {
		t.Fatal("expected error for encoded slash postID, got nil")
	}
	if !contains(err.Error(), "invalid post ID") {
		t.Errorf("expected 'invalid post ID' error, got %q", err.Error())
	}
}

func TestValidatePostID_BlocksEmptyID(t *testing.T) {
	client := meta.NewClient("test-token", meta.WithRetryCount(0))

	_, err := client.GetPost(context.Background(), "")
	if err == nil {
		t.Fatal("expected error for empty postID, got nil")
	}
	if !contains(err.Error(), "invalid post ID") {
		t.Errorf("expected 'invalid post ID' error, got %q", err.Error())
	}
}
