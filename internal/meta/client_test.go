package meta_test

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"sync"
	"sync/atomic"
	"testing"
	"time"

	"github.com/spideynolove/fbcli/internal/meta"
)

func TestNewClient(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Header.Get("Authorization") != "Bearer test-token" {
			t.Errorf("expected Bearer test-token, got %s", r.Header.Get("Authorization"))
		}
		w.Header().Set("Content-Type", "application/json")
		json.NewEncoder(w).Encode(map[string]interface{}{"id": "123"})
	}))
	defer srv.Close()

	client := meta.NewClient("test-token", meta.WithBaseURL(srv.URL))
	if client == nil {
		t.Fatal("expected non-nil client")
	}

	var result map[string]interface{}
	err := client.Get(context.Background(), "/me", nil, &result)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if result["id"].(string) != "123" {
		t.Errorf("expected id 123, got %v", result["id"])
	}
}

func TestRetryLogic(t *testing.T) {
	var attempts int32
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		count := atomic.AddInt32(&attempts, 1)
		if count <= 2 {
			w.WriteHeader(500)
			return
		}
		w.Header().Set("Content-Type", "application/json")
		json.NewEncoder(w).Encode(map[string]interface{}{"id": "success"})
	}))
	defer srv.Close()

	client := meta.NewClient("test-token", meta.WithBaseURL(srv.URL), meta.WithRetryCount(3))

	var result map[string]interface{}
	err := client.Get(context.Background(), "/me", nil, &result)
	if err != nil {
		t.Fatalf("expected success after retries, got: %v", err)
	}
	if result["id"].(string) != "success" {
		t.Errorf("expected id 'success', got %v", result["id"])
	}

	finalAttempts := atomic.LoadInt32(&attempts)
	if finalAttempts < 3 {
		t.Errorf("expected at least 3 attempts, got %d", finalAttempts)
	}
}

func TestRetryExponentialBackoff(t *testing.T) {
	var attempts int32
	var timestamps []time.Time
	var mu sync.Mutex

	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		count := atomic.AddInt32(&attempts, 1)
		mu.Lock()
		timestamps = append(timestamps, time.Now())
		mu.Unlock()

		if count <= 2 {
			w.WriteHeader(503)
			return
		}
		w.Header().Set("Content-Type", "application/json")
		json.NewEncoder(w).Encode(map[string]interface{}{"ok": true})
	}))
	defer srv.Close()

	client := meta.NewClient("test-token", meta.WithBaseURL(srv.URL), meta.WithRetryCount(3))

	var result map[string]interface{}
	err := client.Get(context.Background(), "/me", nil, &result)
	if err != nil {
		t.Fatalf("expected success after retries, got: %v", err)
	}

	mu.Lock()
	defer mu.Unlock()
	if len(timestamps) < 3 {
		t.Fatalf("expected at least 3 timestamps, got %d", len(timestamps))
	}

	firstWait := timestamps[1].Sub(timestamps[0])
	if firstWait < 800*time.Millisecond {
		t.Errorf("first retry too fast: %v (expected ~1s)", firstWait)
	}
}

func TestRetryMaxCount(t *testing.T) {
	var attempts int32
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		atomic.AddInt32(&attempts, 1)
		w.WriteHeader(500)
	}))
	defer srv.Close()

	client := meta.NewClient("test-token", meta.WithBaseURL(srv.URL), meta.WithRetryCount(3))

	err := client.Get(context.Background(), "/me", nil, nil)
	if err == nil {
		t.Fatal("expected error when all retries exhausted")
	}

	finalAttempts := atomic.LoadInt32(&attempts)
	if finalAttempts > 4 {
		t.Errorf("expected at most 4 attempts (1 + 3 retries), got %d", finalAttempts)
	}
	if finalAttempts < 3 {
		t.Errorf("expected at least 3 attempts, got %d", finalAttempts)
	}
}

func TestRateLimitBackoff(t *testing.T) {
	var attempts int32
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		count := atomic.AddInt32(&attempts, 1)
		if count == 1 {
			w.Header().Set("Content-Type", "application/json")
			w.Header().Set("X-App-Usage", `{"call_count":90,"total_cputime":30,"total_time":40}`)
			json.NewEncoder(w).Encode(map[string]interface{}{"data": "first"})
			return
		}
		w.Header().Set("Content-Type", "application/json")
		json.NewEncoder(w).Encode(map[string]interface{}{"data": "second"})
	}))
	defer srv.Close()

	client := meta.NewClient("test-token", meta.WithBaseURL(srv.URL))

	var result map[string]interface{}
	err := client.Get(context.Background(), "/me", nil, &result)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
}

func TestRateLimitParseHeaders(t *testing.T) {
	tests := []struct {
		header   string
		expected float64
	}{
		{`{"call_count":50,"total_cputime":30,"total_time":40}`, 50.0},
		{`{"call_count":10,"total_cputime":90,"total_time":40}`, 90.0},
		{`{"call_count":10,"total_cputime":30,"total_time":95}`, 95.0},
		{``, 0.0},
		{`invalid json`, 0.0},
	}

	for _, tt := range tests {
		result := parseRateUsageHeaderExported(tt.header)
		if result != tt.expected {
			t.Errorf("parseRateUsageHeader(%q) = %f, want %f", tt.header, result, tt.expected)
		}
	}
}

func parseRateUsageHeaderExported(header string) float64 {
	return meta.ParseRateUsageHeader(header)
}

func TestTokenExpiryDetection(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(401)
		json.NewEncoder(w).Encode(map[string]interface{}{
			"error": map[string]interface{}{
				"message":       "Error validating access token: Session has expired",
				"type":          "OAuthException",
				"code":          190,
				"error_subcode": 463,
			},
		})
	}))
	defer srv.Close()

	client := meta.NewClient("test-token", meta.WithBaseURL(srv.URL), meta.WithRetryCount(0))

	err := client.Get(context.Background(), "/me", nil, nil)
	if err == nil {
		t.Fatal("expected error for token expiry")
	}

	cliErr, ok := err.(*meta.CLIError)
	if !ok {
		t.Fatalf("expected *CLIError, got %T: %v", err, err)
	}
	if cliErr.Code != 190 {
		t.Errorf("expected code 190, got %d", cliErr.Code)
	}
}

func TestTokenExpiryPromptsReauth(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(401)
		json.NewEncoder(w).Encode(map[string]interface{}{
			"error": map[string]interface{}{
				"message":       "Token expired",
				"type":          "OAuthException",
				"code":          190,
				"error_subcode": 463,
			},
		})
	}))
	defer srv.Close()

	client := meta.NewClient("test-token", meta.WithBaseURL(srv.URL), meta.WithRetryCount(0))

	err := client.Get(context.Background(), "/me", nil, nil)
	if err == nil {
		t.Fatal("expected error")
	}

	cliErr, ok := err.(*meta.CLIError)
	if !ok {
		t.Fatalf("expected *CLIError, got %T: %v", err, err)
	}
	if cliErr.Message != "token expired, please re-authenticate" {
		t.Errorf("expected re-auth message, got %q", cliErr.Message)
	}
}

func TestPermissionErrorMessage(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(403)
		json.NewEncoder(w).Encode(map[string]interface{}{
			"error": map[string]interface{}{
				"message": "Permissions error",
				"type":    "OAuthException",
				"code":    200,
			},
		})
	}))
	defer srv.Close()

	client := meta.NewClient("test-token", meta.WithBaseURL(srv.URL), meta.WithRetryCount(0))

	err := client.Get(context.Background(), "/me", nil, nil)
	if err == nil {
		t.Fatal("expected error")
	}

	cliErr, ok := err.(*meta.CLIError)
	if !ok {
		t.Fatalf("expected *CLIError, got %T: %v", err, err)
	}
	if cliErr.Code != 200 {
		t.Errorf("expected code 200, got %d", cliErr.Code)
	}
	if cliErr.Message != "permission denied: Permissions error" {
		t.Errorf("expected permission denied message, got %q", cliErr.Message)
	}
}

func TestClientWithContext(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		time.Sleep(5 * time.Second)
		w.WriteHeader(200)
	}))
	defer srv.Close()

	client := meta.NewClient("test-token", meta.WithBaseURL(srv.URL), meta.WithRetryCount(0))

	ctx, cancel := context.WithCancel(context.Background())
	cancel()

	err := client.Get(ctx, "/me", nil, nil)
	if err == nil {
		t.Fatal("expected error from cancelled context")
	}
}

func TestParseRateUsageHeader(t *testing.T) {
	result := meta.ParseRateUsageHeader(`{"call_count":50,"total_cputime":30,"total_time":40}`)
	if result != 50.0 {
		t.Errorf("expected 50.0, got %f", result)
	}
}
