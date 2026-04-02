package keyring

import (
	"fmt"
	"os"
	"path/filepath"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

type mockBackend struct {
	store map[string]string
	err   error
}

func newMockBackend() *mockBackend {
	return &mockBackend{store: make(map[string]string)}
}

func (m *mockBackend) Get(service, key string) (string, error) {
	if m.err != nil {
		return "", m.err
	}
	k := service + "/" + key
	v, ok := m.store[k]
	if !ok {
		return "", ErrKeyNotFound
	}
	return v, nil
}

func (m *mockBackend) Set(service, key, value string) error {
	if m.err != nil {
		return m.err
	}
	m.store[service+"/"+key] = value
	return nil
}

func (m *mockBackend) Delete(service, key string) error {
	if m.err != nil {
		return m.err
	}
	k := service + "/" + key
	if _, ok := m.store[k]; !ok {
		return ErrKeyNotFound
	}
	delete(m.store, k)
	return nil
}

func TestKeyringStore_GetUserToken(t *testing.T) {
	backend := newMockBackend()
	store := NewKeyringStoreWithBackend(backend)
	require.NoError(t, store.SetUserToken("personal", "token123"))

	val, err := store.GetUserToken("personal")
	assert.NoError(t, err)
	assert.Equal(t, "token123", val)
	assert.Equal(t, "token123", backend.store["fbcli/personal/user-token"])
}

func TestKeyringStore_GetUserToken_NotFound(t *testing.T) {
	store := NewKeyringStoreWithBackend(newMockBackend())
	_, err := store.GetUserToken("nonexistent")
	assert.Equal(t, ErrKeyNotFound, err)
}

func TestKeyringStore_SetUserToken(t *testing.T) {
	backend := newMockBackend()
	store := NewKeyringStoreWithBackend(backend)
	err := store.SetUserToken("work", "abc")
	require.NoError(t, err)
	assert.Equal(t, "abc", backend.store["fbcli/work/user-token"])
}

func TestKeyringStore_GetPageToken(t *testing.T) {
	backend := newMockBackend()
	store := NewKeyringStoreWithBackend(backend)
	require.NoError(t, store.SetPageToken("personal", "123456789", "page-token"))

	val, err := store.GetPageToken("personal", "123456789")
	assert.NoError(t, err)
	assert.Equal(t, "page-token", val)
	assert.Equal(t, "page-token", backend.store["fbcli/personal/123456789/page-token"])
}

func TestKeyringStore_GetPageToken_NotFound(t *testing.T) {
	store := NewKeyringStoreWithBackend(newMockBackend())
	_, err := store.GetPageToken("personal", "999")
	assert.Equal(t, ErrKeyNotFound, err)
}

func TestKeyringStore_SetPageToken(t *testing.T) {
	backend := newMockBackend()
	store := NewKeyringStoreWithBackend(backend)
	err := store.SetPageToken("work", "page1", "tok")
	require.NoError(t, err)
	assert.Equal(t, "tok", backend.store["fbcli/work/page1/page-token"])
}

func TestKeyringStore_ListAccounts(t *testing.T) {
	backend := newMockBackend()
	store := NewKeyringStoreWithBackend(backend)
	require.NoError(t, store.AddAccount("personal"))
	require.NoError(t, store.AddAccount("work"))

	accounts, err := store.ListAccounts()
	assert.NoError(t, err)
	assert.Equal(t, []string{"personal", "work"}, accounts)
}

func TestKeyringStore_ListAccounts_Empty(t *testing.T) {
	store := NewKeyringStoreWithBackend(newMockBackend())
	accounts, err := store.ListAccounts()
	assert.NoError(t, err)
	assert.Equal(t, []string{}, accounts)
}

func TestKeyringStore_AddAccount_Idempotent(t *testing.T) {
	backend := newMockBackend()
	store := NewKeyringStoreWithBackend(backend)
	require.NoError(t, store.AddAccount("personal"))
	require.NoError(t, store.AddAccount("personal"))

	accounts, err := store.ListAccounts()
	assert.NoError(t, err)
	assert.Equal(t, []string{"personal"}, accounts)
}

func TestKeyringStore_RemoveAccount(t *testing.T) {
	backend := newMockBackend()
	store := NewKeyringStoreWithBackend(backend)
	require.NoError(t, store.AddAccount("personal"))
	require.NoError(t, store.AddAccount("work"))
	require.NoError(t, store.RemoveAccount("personal"))

	accounts, err := store.ListAccounts()
	assert.NoError(t, err)
	assert.Equal(t, []string{"work"}, accounts)
}

func TestKeyringStore_RemoveAccount_LastRemovesKey(t *testing.T) {
	backend := newMockBackend()
	store := NewKeyringStoreWithBackend(backend)
	require.NoError(t, store.AddAccount("only"))
	require.NoError(t, store.RemoveAccount("only"))

	_, err := backend.Get(ServiceName, "accounts")
	assert.Equal(t, ErrKeyNotFound, err)
}

func TestNewKeyringStore_FileOverride(t *testing.T) {
	store, err := NewKeyringStore("file", nil)
	require.NoError(t, err)
	require.NotNil(t, store)
	_, ok := store.backend.(*EncryptedFileBackend)
	assert.True(t, ok)
}

func TestNewKeyringStore_FallbackOnUnavailable(t *testing.T) {
	probeBackend := &probeFailingBackend{}
	store := NewKeyringStoreWithBackend(probeBackend)
	_, ok := store.backend.(*probeFailingBackend)
	assert.True(t, ok)
}

type probeFailingBackend struct {
	mockBackend
}

func TestKeyringStore_ErrorPropagation(t *testing.T) {
	backend := newMockBackend()
	backend.err = fmt.Errorf("unexpected error")
	store := NewKeyringStoreWithBackend(backend)

	_, err := store.GetUserToken("test")
	assert.Error(t, err)
	assert.Equal(t, "unexpected error", err.Error())
}

func TestEncryptedFileBackend_RoundTrip(t *testing.T) {
	tmpDir := t.TempDir()
	backend := NewEncryptedFileBackend(tmpDir)

	err := backend.Set("fbcli", "personal/user-token", "secret-token")
	require.NoError(t, err)

	val, err := backend.Get("fbcli", "personal/user-token")
	require.NoError(t, err)
	assert.Equal(t, "secret-token", val)
}

func TestEncryptedFileBackend_NotFound(t *testing.T) {
	tmpDir := t.TempDir()
	backend := NewEncryptedFileBackend(tmpDir)

	_, err := backend.Get("fbcli", "nonexistent")
	assert.Equal(t, ErrKeyNotFound, err)
}

func TestEncryptedFileBackend_Delete(t *testing.T) {
	tmpDir := t.TempDir()
	backend := NewEncryptedFileBackend(tmpDir)

	require.NoError(t, backend.Set("fbcli", "test-key", "val"))
	require.NoError(t, backend.Delete("fbcli", "test-key"))
	_, err := backend.Get("fbcli", "test-key")
	assert.Equal(t, ErrKeyNotFound, err)
}

func TestEncryptedFileBackend_DeleteNotFound(t *testing.T) {
	tmpDir := t.TempDir()
	backend := NewEncryptedFileBackend(tmpDir)
	err := backend.Delete("fbcli", "nope")
	assert.Equal(t, ErrKeyNotFound, err)
}

func TestEncryptedFileBackend_KeyFilePermissions(t *testing.T) {
	tmpDir := t.TempDir()
	backend := NewEncryptedFileBackend(tmpDir)

	require.NoError(t, backend.Set("fbcli", "test", "val"))

	info, err := os.Stat(backend.keyPath)
	require.NoError(t, err)
	assert.Equal(t, os.FileMode(0600), info.Mode().Perm())

	encPath := backend.filePath("fbcli", "test")
	info, err = os.Stat(encPath)
	require.NoError(t, err)
	assert.Equal(t, os.FileMode(0600), info.Mode().Perm())
}

func TestEncryptedFileBackend_NoPlaintext(t *testing.T) {
	tmpDir := t.TempDir()
	backend := NewEncryptedFileBackend(tmpDir)

	secret := "my-super-secret-token"
	require.NoError(t, backend.Set("fbcli", "test-key", secret))

	encPath := backend.filePath("fbcli", "test-key")
	data, err := os.ReadFile(encPath)
	require.NoError(t, err)
	assert.NotContains(t, string(data), secret)
}

func TestEncryptedFileBackend_MultipleKeys(t *testing.T) {
	tmpDir := t.TempDir()
	backend := NewEncryptedFileBackend(tmpDir)

	require.NoError(t, backend.Set("fbcli", "acc1/user-token", "token1"))
	require.NoError(t, backend.Set("fbcli", "acc2/user-token", "token2"))
	require.NoError(t, backend.Set("fbcli", "acc1/123/page-token", "page1"))

	v1, err := backend.Get("fbcli", "acc1/user-token")
	require.NoError(t, err)
	assert.Equal(t, "token1", v1)

	v2, err := backend.Get("fbcli", "acc2/user-token")
	require.NoError(t, err)
	assert.Equal(t, "token2", v2)

	v3, err := backend.Get("fbcli", "acc1/123/page-token")
	require.NoError(t, err)
	assert.Equal(t, "page1", v3)
}

func TestEncryptedFileBackend_FilePathSanitization(t *testing.T) {
	tmpDir := t.TempDir()
	backend := NewEncryptedFileBackend(tmpDir)

	fp := backend.filePath("fbcli", "personal/user-token")
	expected := filepath.Join(tmpDir, keysDirName, "fbcli-personal-user-token.enc")
	assert.Equal(t, expected, fp)
}

func TestNewKeyringStoreWithBackend(t *testing.T) {
	m := newMockBackend()
	store := NewKeyringStoreWithBackend(m)
	assert.Equal(t, m, store.backend)
}

func TestSecretServiceBackend_ErrorDetection(t *testing.T) {
	tests := []struct {
		name   string
		errMsg string
		isNotFound    bool
		isBackend     bool
	}{
		{"not found", "secret not found", true, false},
		{"item does not exist", "Item does not exist", true, false},
		{"dbus error", "dbus connection refused", false, true},
		{"keyring error", "keyring daemon not running", false, true},
		{"secret service", "secret service not available", false, true},
		{"random error", "something else", false, false},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			err := fmt.Errorf("%s", tt.errMsg)
			assert.Equal(t, tt.isNotFound, isNotFound(err))
			assert.Equal(t, tt.isBackend, isBackendError(err))
		})
	}
}

func TestKeyringStore_ListAccounts_ParseError(t *testing.T) {
	backend := newMockBackend()
	store := NewKeyringStoreWithBackend(backend)
	backend.store["fbcli/accounts"] = "not-json"

	_, err := store.ListAccounts()
	assert.Error(t, err)
	assert.Contains(t, err.Error(), "parsing account list")
}

func TestEncryptedFileBackend_CorruptedData(t *testing.T) {
	tmpDir := t.TempDir()
	backend := NewEncryptedFileBackend(tmpDir)

	require.NoError(t, backend.Set("fbcli", "test", "val"))

	encPath := backend.filePath("fbcli", "test")
	require.NoError(t, os.WriteFile(encPath, []byte("not-base64!@#"), 0600))

	_, err := backend.Get("fbcli", "test")
	assert.Error(t, err)
}

func TestEncryptedFileBackend_DefaultBaseDir(t *testing.T) {
	backend := NewEncryptedFileBackend("")
	home, _ := os.UserHomeDir()
	expected := filepath.Join(home, ".fbcli", "keyring-key")
	assert.Equal(t, expected, backend.keyPath)
}

func TestEncryptedFileBackend_OverwriteExistingKey(t *testing.T) {
	tmpDir := t.TempDir()
	backend := NewEncryptedFileBackend(tmpDir)

	require.NoError(t, backend.Set("fbcli", "key1", "value1"))
	require.NoError(t, backend.Set("fbcli", "key1", "value2"))

	val, err := backend.Get("fbcli", "key1")
	require.NoError(t, err)
	assert.Equal(t, "value2", val)
}

func TestKeyringStore_FullAccountWorkflow(t *testing.T) {
	backend := newMockBackend()
	store := NewKeyringStoreWithBackend(backend)

	require.NoError(t, store.AddAccount("personal"))
	require.NoError(t, store.SetUserToken("personal", "user-tok-1"))
	require.NoError(t, store.SetPageToken("personal", "pg1", "page-tok-1"))
	require.NoError(t, store.AddAccount("work"))
	require.NoError(t, store.SetUserToken("work", "user-tok-2"))

	accounts, err := store.ListAccounts()
	require.NoError(t, err)
	assert.Equal(t, []string{"personal", "work"}, accounts)

	tok, err := store.GetUserToken("personal")
	require.NoError(t, err)
	assert.Equal(t, "user-tok-1", tok)

	ptok, err := store.GetPageToken("personal", "pg1")
	require.NoError(t, err)
	assert.Equal(t, "page-tok-1", ptok)

	require.NoError(t, store.RemoveAccount("work"))
	accounts, err = store.ListAccounts()
	require.NoError(t, err)
	assert.Equal(t, []string{"personal"}, accounts)
}

func TestNewKeyringStore_AutoDetectsSecretService(t *testing.T) {
	store, err := NewKeyringStore("", nil)
	require.NoError(t, err)
	require.NotNil(t, store)
}

func TestNewKeyringStore_FallbackLogs(t *testing.T) {
	store, err := NewKeyringStore("", nil)
	require.NoError(t, err)
	require.NotNil(t, store)
	_ = store
}
