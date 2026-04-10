package meta_test

import (
	"encoding/json"
	"testing"

	"github.com/spideynolove/fbcli/internal/meta"
)

func TestNormalizeError_MetaErrorCode(t *testing.T) {
	body := []byte(`{"error":{"code":190,"message":"Invalid token","type":"OAuthException"}}`)
	err := meta.NormalizeError(body, 401)

	if err == nil {
		t.Fatal("expected non-nil CLIError")
	}
	if err.Code != 190 {
		t.Errorf("expected Code 190, got %d", err.Code)
	}
	if err.Message != "Invalid token" {
		t.Errorf("expected Message 'Invalid token', got %q", err.Message)
	}
}

func TestNormalizeError_RetryableFlag(t *testing.T) {
	transientBody := []byte(`{"error":{"code":100,"message":"temp","type":"OAuthException","is_transient":true}}`)
	err := meta.NormalizeError(transientBody, 500)
	if err == nil {
		t.Fatal("expected non-nil CLIError")
	}
	if !err.Retryable {
		t.Error("expected Retryable true for is_transient:true")
	}

	apiTempBody := []byte(`{"error":{"code":1,"message":"temp","type":"OAuthException"}}`)
	err2 := meta.NormalizeError(apiTempBody, 500)
	if err2 == nil {
		t.Fatal("expected non-nil CLIError")
	}
	if !err2.Retryable {
		t.Error("expected Retryable true for code 1")
	}

	apiTemp2Body := []byte(`{"error":{"code":2,"message":"temp","type":"OAuthException"}}`)
	err3 := meta.NormalizeError(apiTemp2Body, 500)
	if err3 == nil {
		t.Fatal("expected non-nil CLIError")
	}
	if !err3.Retryable {
		t.Error("expected Retryable true for code 2")
	}

	nonRetryableBody := []byte(`{"error":{"code":100,"message":"perm","type":"OAuthException"}}`)
	err4 := meta.NormalizeError(nonRetryableBody, 400)
	if err4 == nil {
		t.Fatal("expected non-nil CLIError")
	}
	if err4.Retryable {
		t.Error("expected Retryable false for non-transient error")
	}
}

func TestNormalizeError_ExitCodes(t *testing.T) {
	errBody := []byte(`{"error":{"code":190,"message":"Invalid token","type":"OAuthException"}}`)
	err := meta.NormalizeError(errBody, 401)
	if err == nil {
		t.Fatal("expected non-nil CLIError")
	}
	if err.ExitCode != meta.ExitCodeAPIError {
		t.Errorf("expected ExitCode %d, got %d", meta.ExitCodeAPIError, err.ExitCode)
	}

	successBody := []byte(`{"id":"12345","name":"Test Page"}`)
	err2 := meta.NormalizeError(successBody, 200)
	if err2 != nil {
		t.Errorf("expected nil for success response, got %+v", err2)
	}
}

func TestNormalizeError_TokenExpired(t *testing.T) {
	body := []byte(`{"error":{"code":190,"message":"Error validating access token: Session has expired","type":"OAuthException","error_subcode":463}}`)
	err := meta.NormalizeError(body, 401)

	if err == nil {
		t.Fatal("expected non-nil CLIError")
	}
	if err.Code != 190 {
		t.Errorf("expected Code 190, got %d", err.Code)
	}
	if err.ExitCode != meta.ExitCodeAPIError {
		t.Errorf("expected ExitCode %d, got %d", meta.ExitCodeAPIError, err.ExitCode)
	}
	if err.Message == "" {
		t.Error("expected non-empty message")
	}
	if err.Message != "token expired, please re-authenticate" {
		t.Errorf("expected message containing expired, got %q", err.Message)
	}
}

func TestNormalizeError_PermissionDenied(t *testing.T) {
	body := []byte(`{"error":{"code":200,"message":"Permissions error","type":"OAuthException"}}`)
	err := meta.NormalizeError(body, 403)

	if err == nil {
		t.Fatal("expected non-nil CLIError")
	}
	if err.Code != 200 {
		t.Errorf("expected Code 200, got %d", err.Code)
	}
	if err.Message == "" {
		t.Error("expected non-empty message")
	}
	if err.Message != "permission denied: Permissions error" {
		t.Errorf("expected 'permission denied: ...', got %q", err.Message)
	}
}

func TestCLIErrorJSONOutput(t *testing.T) {
	cliErr := &meta.CLIError{
		Code:      190,
		Message:   "test",
		Retryable: false,
	}

	data, err := json.Marshal(cliErr)
	if err != nil {
		t.Fatalf("failed to marshal CLIError: %v", err)
	}

	var result map[string]interface{}
	if err := json.Unmarshal(data, &result); err != nil {
		t.Fatalf("failed to unmarshal JSON: %v", err)
	}

	if _, ok := result["code"]; !ok {
		t.Error("JSON missing 'code' field")
	}
	if _, ok := result["message"]; !ok {
		t.Error("JSON missing 'message' field")
	}
	if _, ok := result["retryable"]; !ok {
		t.Error("JSON missing 'retryable' field")
	}
	if _, ok := result["ExitCode"]; ok {
		t.Error("JSON should not contain 'ExitCode' field (json:\"-\")")
	}

	if result["code"].(float64) != 190 {
		t.Errorf("expected code 190, got %v", result["code"])
	}
	if result["message"].(string) != "test" {
		t.Errorf("expected message 'test', got %v", result["message"])
	}
}
