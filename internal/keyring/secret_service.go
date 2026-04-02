package keyring

import (
	"strings"

	go_keyring "github.com/zalando/go-keyring"
)

func (s *SecretServiceBackend) Get(service, key string) (string, error) {
	val, err := go_keyring.Get(service, key)
	if err != nil {
		if isNotFound(err) {
			return "", ErrKeyNotFound
		}
		if isBackendError(err) {
			return "", ErrBackendUnavailable
		}
		return "", err
	}
	return val, nil
}

func (s *SecretServiceBackend) Set(service, key, value string) error {
	err := go_keyring.Set(service, key, value)
	if err != nil {
		if isBackendError(err) {
			return ErrBackendUnavailable
		}
		return err
	}
	return nil
}

func (s *SecretServiceBackend) Delete(service, key string) error {
	err := go_keyring.Delete(service, key)
	if err != nil {
		if isNotFound(err) {
			return ErrKeyNotFound
		}
		if isBackendError(err) {
			return ErrBackendUnavailable
		}
		return err
	}
	return nil
}

func isNotFound(err error) bool {
	return strings.Contains(err.Error(), "not found") ||
		strings.Contains(err.Error(), "Item does not exist")
}

func isBackendError(err error) bool {
	msg := err.Error()
	return strings.Contains(msg, "dbus") ||
		strings.Contains(msg, "connection") ||
		strings.Contains(msg, "keyring") ||
		strings.Contains(msg, "secret service")
}
