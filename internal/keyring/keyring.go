package keyring

import (
	"encoding/json"
	"fmt"
	"io"
)

type Store interface {
	GetUserToken(account string) (string, error)
	SetUserToken(account, token string) error
	GetPageToken(account, pageID string) (string, error)
	SetPageToken(account, pageID, token string) error
	ListAccounts() ([]string, error)
	AddAccount(account string) error
	RemoveAccount(account string) error
	GetTokenMeta(account string) (string, error)
	SetTokenMeta(account, metadata string) error
}

type KeyringStore struct {
	backend KeyringBackend
}

func NewKeyringStore(backendOverride string, logOutput io.Writer) (*KeyringStore, error) {
	if backendOverride == "file" {
		backend := NewEncryptedFileBackend("")
		return &KeyringStore{backend: backend}, nil
	}

	ssBackend := &SecretServiceBackend{}
	_, err := ssBackend.Get(ServiceName, "__fbcli_probe__")
	if err == ErrKeyNotFound {
		return &KeyringStore{backend: ssBackend}, nil
	}
	if err == ErrBackendUnavailable {
		if logOutput != nil {
			fmt.Fprintln(logOutput, "warning: secret service unavailable, falling back to encrypted file backend")
		}
		return &KeyringStore{backend: NewEncryptedFileBackend("")}, nil
	}

	return &KeyringStore{backend: ssBackend}, nil
}

func NewKeyringStoreWithBackend(backend KeyringBackend) *KeyringStore {
	return &KeyringStore{backend: backend}
}

func (k *KeyringStore) GetUserToken(account string) (string, error) {
	key := fmt.Sprintf("%s/user-token", account)
	return k.backend.Get(ServiceName, key)
}

func (k *KeyringStore) SetUserToken(account, token string) error {
	key := fmt.Sprintf("%s/user-token", account)
	return k.backend.Set(ServiceName, key, token)
}

func (k *KeyringStore) GetPageToken(account, pageID string) (string, error) {
	key := fmt.Sprintf("%s/%s/page-token", account, pageID)
	return k.backend.Get(ServiceName, key)
}

func (k *KeyringStore) SetPageToken(account, pageID, token string) error {
	key := fmt.Sprintf("%s/%s/page-token", account, pageID)
	return k.backend.Set(ServiceName, key, token)
}

func (k *KeyringStore) ListAccounts() ([]string, error) {
	data, err := k.backend.Get(ServiceName, "accounts")
	if err == ErrKeyNotFound {
		return []string{}, nil
	}
	if err != nil {
		return nil, err
	}

	var accounts []string
	if err := json.Unmarshal([]byte(data), &accounts); err != nil {
		return nil, fmt.Errorf("parsing account list: %w", err)
	}
	return accounts, nil
}

func (k *KeyringStore) AddAccount(account string) error {
	accounts, err := k.ListAccounts()
	if err != nil {
		return err
	}

	for _, a := range accounts {
		if a == account {
			return nil
		}
	}

	accounts = append(accounts, account)
	data, err := json.Marshal(accounts)
	if err != nil {
		return fmt.Errorf("marshaling account list: %w", err)
	}
	return k.backend.Set(ServiceName, "accounts", string(data))
}

func (k *KeyringStore) RemoveAccount(account string) error {
	accounts, err := k.ListAccounts()
	if err != nil {
		return err
	}

	filtered := make([]string, 0, len(accounts))
	for _, a := range accounts {
		if a != account {
			filtered = append(filtered, a)
		}
	}

	if len(filtered) == 0 {
		return k.backend.Delete(ServiceName, "accounts")
	}

	data, err := json.Marshal(filtered)
	if err != nil {
		return fmt.Errorf("marshaling account list: %w", err)
	}
	return k.backend.Set(ServiceName, "accounts", string(data))
}

func (k *KeyringStore) GetTokenMeta(account string) (string, error) {
	key := fmt.Sprintf("%s/token-metadata", account)
	return k.backend.Get(ServiceName, key)
}

func (k *KeyringStore) SetTokenMeta(account, metadata string) error {
	key := fmt.Sprintf("%s/token-metadata", account)
	return k.backend.Set(ServiceName, key, metadata)
}
