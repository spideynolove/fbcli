package keyring

import (
	"crypto/aes"
	"crypto/cipher"
	"crypto/rand"
	"encoding/base64"
	"fmt"
	"os"
	"path/filepath"
	"strings"
)

const (
	keyFileName      = "keyring-key"
	keysDirName      = "keys"
	keyFilePerms     = 0600
	encFilePerms     = 0600
	baseDirName      = ".fbcli"
	nonceSize        = 12
)

func NewEncryptedFileBackend(baseDir string) *EncryptedFileBackend {
	if baseDir == "" {
		home, _ := os.UserHomeDir()
		baseDir = filepath.Join(home, baseDirName)
	}
	return &EncryptedFileBackend{
		baseDir: baseDir,
		keyPath: filepath.Join(baseDir, keyFileName),
	}
}

func (e *EncryptedFileBackend) Get(service, key string) (string, error) {
	fp := e.filePath(service, key)
	data, err := os.ReadFile(fp)
	if err != nil {
		if os.IsNotExist(err) {
			return "", ErrKeyNotFound
		}
		return "", err
	}

	encKey, err := e.loadOrGenerateKey()
	if err != nil {
		return "", err
	}

	decoded, err := base64.StdEncoding.DecodeString(string(data))
	if err != nil {
		return "", fmt.Errorf("decoding stored value: %w", err)
	}

	plaintext, err := decrypt(encKey, decoded)
	if err != nil {
		return "", fmt.Errorf("decrypting value: %w", err)
	}

	return string(plaintext), nil
}

func (e *EncryptedFileBackend) Set(service, key, value string) error {
	encKey, err := e.loadOrGenerateKey()
	if err != nil {
		return err
	}

	encrypted, err := encrypt(encKey, []byte(value))
	if err != nil {
		return fmt.Errorf("encrypting value: %w", err)
	}

	encoded := base64.StdEncoding.EncodeToString(encrypted)
	fp := e.filePath(service, key)

	if err := os.MkdirAll(filepath.Dir(fp), 0700); err != nil {
		return err
	}

	return os.WriteFile(fp, []byte(encoded), encFilePerms)
}

func (e *EncryptedFileBackend) Delete(service, key string) error {
	fp := e.filePath(service, key)
	err := os.Remove(fp)
	if err != nil {
		if os.IsNotExist(err) {
			return ErrKeyNotFound
		}
		return err
	}
	return nil
}

func (e *EncryptedFileBackend) filePath(service, key string) string {
	safeKey := strings.ReplaceAll(key, "/", "-")
	safeService := strings.ReplaceAll(service, "/", "-")
	return filepath.Join(e.baseDir, keysDirName, fmt.Sprintf("%s-%s.enc", safeService, safeKey))
}

func (e *EncryptedFileBackend) loadOrGenerateKey() ([]byte, error) {
	data, err := os.ReadFile(e.keyPath)
	if err == nil && len(data) == 32 {
		return data, nil
	}

	if err != nil && !os.IsNotExist(err) {
		return nil, fmt.Errorf("reading encryption key: %w", err)
	}

	key := make([]byte, 32)
	if _, err := rand.Read(key); err != nil {
		return nil, fmt.Errorf("generating encryption key: %w", err)
	}

	if err := os.MkdirAll(filepath.Dir(e.keyPath), 0700); err != nil {
		return nil, err
	}

	if err := os.WriteFile(e.keyPath, key, keyFilePerms); err != nil {
		return nil, fmt.Errorf("writing encryption key: %w", err)
	}

	return key, nil
}

func encrypt(key, plaintext []byte) ([]byte, error) {
	block, err := aes.NewCipher(key)
	if err != nil {
		return nil, err
	}

	gcm, err := cipher.NewGCM(block)
	if err != nil {
		return nil, err
	}

	nonce := make([]byte, gcm.NonceSize())
	if _, err := rand.Read(nonce); err != nil {
		return nil, err
	}

	encrypted := gcm.Seal(nonce, nonce, plaintext, nil)
	return encrypted, nil
}

func decrypt(key, data []byte) ([]byte, error) {
	block, err := aes.NewCipher(key)
	if err != nil {
		return nil, err
	}

	gcm, err := cipher.NewGCM(block)
	if err != nil {
		return nil, err
	}

	nonceSize := gcm.NonceSize()
	if len(data) < nonceSize {
		return nil, fmt.Errorf("ciphertext too short")
	}

	nonce, ciphertext := data[:nonceSize], data[nonceSize:]
	return gcm.Open(nil, nonce, ciphertext, nil)
}
