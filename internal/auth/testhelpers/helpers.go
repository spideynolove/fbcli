package testhelpers

import (
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"strconv"

	"github.com/spideynolove/fbcli/internal/keyring"
)

type MockKeyringBackend struct {
	data map[string]string
}

func NewMockKeyringBackend() *MockKeyringBackend {
	return &MockKeyringBackend{
		data: make(map[string]string),
	}
}

func (m *MockKeyringBackend) Get(service, key string) (string, error) {
	k := service + "/" + key
	v, ok := m.data[k]
	if !ok {
		return "", keyring.ErrKeyNotFound
	}
	return v, nil
}

func (m *MockKeyringBackend) Set(service, key, value string) error {
	k := service + "/" + key
	m.data[k] = value
	return nil
}

func (m *MockKeyringBackend) Delete(service, key string) error {
	k := service + "/" + key
	_, ok := m.data[k]
	if !ok {
		return keyring.ErrKeyNotFound
	}
	delete(m.data, k)
	return nil
}

func (m *MockKeyringBackend) Data() map[string]string {
	return m.data
}

func NewMockStore() (*keyring.KeyringStore, *MockKeyringBackend) {
	mock := NewMockKeyringBackend()
	store := keyring.NewKeyringStoreWithBackend(mock)
	return store, mock
}

func NewMockFacebookServer(handler http.HandlerFunc) *httptest.Server {
	return httptest.NewServer(handler)
}

func TokenExchangeHandler(accessToken string, expiresIn int64) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		resp := map[string]interface{}{
			"access_token": accessToken,
			"token_type":   "bearer",
			"expires_in":   expiresIn,
		}
		json.NewEncoder(w).Encode(resp)
	}
}

func DebugTokenHandler(isValid bool, userID string, scopes []string, expiresAt int64) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		inputToken := r.URL.Query().Get("input_token")

		data := map[string]interface{}{
			"app_id":     "test-app-id",
			"type":       "PAGE",
			"application": "Test App",
			"expires_at":  expiresAt,
			"is_valid":    isValid,
			"scopes":      scopes,
		}
		if userID != "" {
			data["user_id"] = userID
		}
		if inputToken != "" {
			data["input_token"] = inputToken
		}
		resp := map[string]interface{}{
			"data": data,
		}
		json.NewEncoder(w).Encode(resp)
	}
}

func PagesHandler(pages []map[string]interface{}) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		resp := map[string]interface{}{
			"data": pages,
		}
		json.NewEncoder(w).Encode(resp)
	}
}

func ErrorHandler(statusCode int, message string) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(statusCode)
		resp := map[string]interface{}{
			"error": map[string]interface{}{
				"message": message,
				"type":    "OAuthException",
				"code":    statusCode,
				"error_subcode": strconv.Itoa(statusCode),
			},
		}
		json.NewEncoder(w).Encode(resp)
	}
}

func FormatGraphError(code int, msg string, subcode int) map[string]interface{} {
	return map[string]interface{}{
		"error": map[string]interface{}{
			"message":      msg,
			"type":         "OAuthException",
			"code":         code,
			"error_subcode": fmt.Sprintf("%d", subcode),
		},
	}
}
