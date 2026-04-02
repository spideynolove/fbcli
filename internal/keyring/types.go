package keyring

import "errors"

const ServiceName = "fbcli"

type BackendType string

const (
	BackendAuto          BackendType = "auto"
	BackendFile          BackendType = "file"
	BackendSecretService BackendType = "secret-service"
)

var (
	ErrBackendUnavailable = errors.New("keyring backend unavailable")
	ErrKeyNotFound        = errors.New("key not found")
	ErrInvalidKey         = errors.New("invalid key format")
)

type KeyringBackend interface {
	Get(service, key string) (string, error)
	Set(service, key, value string) error
	Delete(service, key string) error
}

type SecretServiceBackend struct{}

type EncryptedFileBackend struct {
	baseDir string
	keyPath string
}
