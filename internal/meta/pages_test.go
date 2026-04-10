package meta_test

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"sync/atomic"
	"testing"

	"github.com/spideynolove/fbcli/internal/meta"
)

func newTestPagesClient(handler http.HandlerFunc) *meta.Client {
	srv := httptest.NewServer(handler)
	return meta.NewClient("test-token", meta.WithBaseURL(srv.URL), meta.WithRetryCount(0))
}

func TestGetPages(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/me/accounts" {
			t.Errorf("expected path /me/accounts, got %s", r.URL.Path)
		}
		if r.URL.Query().Get("fields") == "" {
			t.Error("expected fields parameter")
		}
		w.Header().Set("Content-Type", "application/json")
		json.NewEncoder(w).Encode(map[string]interface{}{
			"data": []map[string]interface{}{
				{
					"id":           "123",
					"name":         "Test Page",
					"category":     "BUSINESS",
					"access_token": "pat123",
					"tasks":        []string{"MANAGE"},
				},
			},
			"paging": map[string]interface{}{
				"cursors": map[string]string{
					"before": "abc",
					"after":  "def",
				},
				"next": "/me/accounts?after=def",
			},
		})
	}))
	defer srv.Close()

	client := meta.NewClient("test-token", meta.WithBaseURL(srv.URL), meta.WithRetryCount(0))

	pages, result, err := client.GetPages(context.Background(), 0, "")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if len(pages) != 1 {
		t.Fatalf("expected 1 page, got %d", len(pages))
	}
	if pages[0].ID != "123" {
		t.Errorf("expected ID '123', got %q", pages[0].ID)
	}
	if pages[0].Name != "Test Page" {
		t.Errorf("expected Name 'Test Page', got %q", pages[0].Name)
	}
	if pages[0].Category != "BUSINESS" {
		t.Errorf("expected Category 'BUSINESS', got %q", pages[0].Category)
	}
	if pages[0].AccessToken != "pat123" {
		t.Errorf("expected AccessToken 'pat123', got %q", pages[0].AccessToken)
	}
	if len(pages[0].Tasks) != 1 || pages[0].Tasks[0] != "MANAGE" {
		t.Errorf("expected Tasks ['MANAGE'], got %v", pages[0].Tasks)
	}
	if result == nil {
		t.Fatal("expected non-nil result")
	}
	if result.Paging == nil {
		t.Fatal("expected non-nil paging")
	}
	if result.Paging.Cursors.After != "def" {
		t.Errorf("expected after cursor 'def', got %q", result.Paging.Cursors.After)
	}
}

func TestGetPagesPagination(t *testing.T) {
	var callCount int32
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		count := atomic.AddInt32(&callCount, 1)
		w.Header().Set("Content-Type", "application/json")
		if count == 1 {
			json.NewEncoder(w).Encode(map[string]interface{}{
				"data": []map[string]interface{}{
					{
						"id":           "123",
						"name":         "Page One",
						"category":     "BUSINESS",
						"access_token": "pat123",
						"tasks":        []string{"MANAGE"},
					},
				},
				"paging": map[string]interface{}{
					"cursors": map[string]string{
						"before": "abc",
						"after":  "def",
					},
					"next": "/me/accounts?after=def",
				},
			})
			return
		}
		json.NewEncoder(w).Encode(map[string]interface{}{
			"data": []interface{}{},
		})
	}))
	defer srv.Close()

	client := meta.NewClient("test-token", meta.WithBaseURL(srv.URL), meta.WithRetryCount(0))

	pages, result, err := client.GetPages(context.Background(), 0, "")
	if err != nil {
		t.Fatalf("unexpected error on first call: %v", err)
	}
	if len(pages) != 1 {
		t.Fatalf("expected 1 page on first call, got %d", len(pages))
	}
	if result == nil || result.Paging == nil {
		t.Fatal("expected paging on first call")
	}

	pages2, _, err := client.GetPages(context.Background(), 0, result.Paging.Cursors.After)
	if err != nil {
		t.Fatalf("unexpected error on second call: %v", err)
	}
	if len(pages2) != 0 {
		t.Errorf("expected 0 pages on second call, got %d", len(pages2))
	}

	totalPages := len(pages) + len(pages2)
	if totalPages != 1 {
		t.Errorf("expected total 1 page across both calls, got %d", totalPages)
	}
}

func TestGetPagesEmptyResult(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		json.NewEncoder(w).Encode(map[string]interface{}{
			"data": []interface{}{},
		})
	}))
	defer srv.Close()

	client := meta.NewClient("test-token", meta.WithBaseURL(srv.URL), meta.WithRetryCount(0))

	pages, _, err := client.GetPages(context.Background(), 0, "")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if len(pages) != 0 {
		t.Errorf("expected 0 pages, got %d", len(pages))
	}
}

func TestGetPagesErrorResponse(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(401)
		json.NewEncoder(w).Encode(map[string]interface{}{
			"error": map[string]interface{}{
				"message": "token expired",
				"type":    "OAuthException",
				"code":    190,
			},
		})
	}))
	defer srv.Close()

	client := meta.NewClient("test-token", meta.WithBaseURL(srv.URL), meta.WithRetryCount(0))

	_, _, err := client.GetPages(context.Background(), 0, "")
	if err == nil {
		t.Fatal("expected error, got nil")
	}
	cliErr, ok := err.(*meta.CLIError)
	if !ok {
		t.Fatalf("expected *CLIError, got %T: %v", err, err)
	}
	if cliErr.Code != 190 {
		t.Errorf("expected code 190, got %d", cliErr.Code)
	}
}

func TestGetPageByID(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/123" {
			t.Errorf("expected path /123, got %s", r.URL.Path)
		}
		if r.URL.Query().Get("fields") == "" {
			t.Error("expected fields parameter")
		}
		w.Header().Set("Content-Type", "application/json")
		json.NewEncoder(w).Encode(map[string]interface{}{
			"id":       "123",
			"name":     "Test Page",
			"category": "BUSINESS",
			"tasks":    []string{"MANAGE"},
		})
	}))
	defer srv.Close()

	client := meta.NewClient("test-token", meta.WithBaseURL(srv.URL), meta.WithRetryCount(0))

	page, err := client.GetPageByID(context.Background(), "123")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if page == nil {
		t.Fatal("expected non-nil page")
	}
	if page.Name != "Test Page" {
		t.Errorf("expected Name 'Test Page', got %q", page.Name)
	}
	if page.ID != "123" {
		t.Errorf("expected ID '123', got %q", page.ID)
	}
}

func TestGetPageByIDNotFound(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(404)
		json.NewEncoder(w).Encode(map[string]interface{}{
			"error": map[string]interface{}{
				"message": "Page not found",
				"type":    "GraphMethodException",
				"code":    100,
			},
		})
	}))
	defer srv.Close()

	client := meta.NewClient("test-token", meta.WithBaseURL(srv.URL), meta.WithRetryCount(0))

	_, err := client.GetPageByID(context.Background(), "999")
	if err == nil {
		t.Fatal("expected error, got nil")
	}
	cliErr, ok := err.(*meta.CLIError)
	if !ok {
		t.Fatalf("expected *CLIError, got %T: %v", err, err)
	}
	if cliErr.Code != 100 {
		t.Errorf("expected code 100, got %d", cliErr.Code)
	}
}

func TestGetPageByIDBlocksPathTraversal(t *testing.T) {
	client := meta.NewClient("test-token", meta.WithRetryCount(0))

	_, err := client.GetPageByID(context.Background(), "../me")
	if err == nil {
		t.Fatal("expected error for path traversal pageID, got nil")
	}
	if !contains(err.Error(), "invalid page ID") {
		t.Errorf("expected 'invalid page ID' error, got %q", err.Error())
	}
}

func TestGetPageByIDBlocksQueryInjection(t *testing.T) {
	client := meta.NewClient("test-token", meta.WithRetryCount(0))

	_, err := client.GetPageByID(context.Background(), "123?access_token=stolen")
	if err == nil {
		t.Fatal("expected error for query injection pageID, got nil")
	}
	if !contains(err.Error(), "invalid page ID") {
		t.Errorf("expected 'invalid page ID' error, got %q", err.Error())
	}
}

func TestGetPageByIDBlocksPathInjection(t *testing.T) {
	client := meta.NewClient("test-token", meta.WithRetryCount(0))

	_, err := client.GetPageByID(context.Background(), "123/permissions")
	if err == nil {
		t.Fatal("expected error for path injection pageID, got nil")
	}
	if !contains(err.Error(), "invalid page ID") {
		t.Errorf("expected 'invalid page ID' error, got %q", err.Error())
	}
}

func TestGetPageByIDBlocksFragmentInjection(t *testing.T) {
	client := meta.NewClient("test-token", meta.WithRetryCount(0))

	_, err := client.GetPageByID(context.Background(), "123#fragment")
	if err == nil {
		t.Fatal("expected error for fragment injection pageID, got nil")
	}
	if !contains(err.Error(), "invalid page ID") {
		t.Errorf("expected 'invalid page ID' error, got %q", err.Error())
	}
}

func TestGetPageByIDBlocksEncodedSlash(t *testing.T) {
	client := meta.NewClient("test-token", meta.WithRetryCount(0))

	_, err := client.GetPageByID(context.Background(), "123%2Fpermissions")
	if err == nil {
		t.Fatal("expected error for encoded slash pageID, got nil")
	}
	if !contains(err.Error(), "invalid page ID") {
		t.Errorf("expected 'invalid page ID' error, got %q", err.Error())
	}
}

func contains(s, substr string) bool {
	return len(s) >= len(substr) && (s == substr || len(s) > 0 && containsStr(s, substr))
}

func containsStr(s, substr string) bool {
	for i := 0; i <= len(s)-len(substr); i++ {
		if s[i:i+len(substr)] == substr {
			return true
		}
	}
	return false
}
