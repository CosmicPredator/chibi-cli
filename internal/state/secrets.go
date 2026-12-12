package state

import (
	"crypto/aes"
	"crypto/cipher"
	"crypto/rand"
	"database/sql"
	"errors"
	"fmt"
	"io"
)

// GetSecret reads and decrypts a named secret from the local SQLite database.
func GetSecret(path, name string, key []byte) (string, bool, error) {
	db, err := openDatabase(path)
	if err != nil {
		return "", false, fmt.Errorf("open secrets database: %w", err)
	}
	defer db.Close()
	if err := initialize(db); err != nil {
		return "", false, err
	}
	var encrypted []byte
	err = db.QueryRow(`SELECT value FROM secrets WHERE name = ?`, name).Scan(&encrypted)
	if errors.Is(err, sql.ErrNoRows) {
		return "", false, nil
	}
	if err != nil {
		return "", false, fmt.Errorf("read secret: %w", err)
	}
	value, err := decryptSecret(encrypted, key)
	if err != nil {
		return "", false, fmt.Errorf("decrypt secret %q: %w", name, err)
	}
	return string(value), true, nil
}

// SetSecret encrypts and stores a named secret in the local SQLite database.
func SetSecret(path, name, value string, key []byte) error {
	encrypted, err := encryptSecret([]byte(value), key)
	if err != nil {
		return err
	}
	db, err := openDatabase(path)
	if err != nil {
		return fmt.Errorf("open secrets database: %w", err)
	}
	defer db.Close()
	if err := initialize(db); err != nil {
		return err
	}
	if _, err := db.Exec(`INSERT INTO secrets(name, value) VALUES(?, ?) ON CONFLICT(name) DO UPDATE SET value = excluded.value`, name, encrypted); err != nil {
		return fmt.Errorf("save secret: %w", err)
	}
	return nil
}

// DeleteSecret removes a named secret from the local SQLite database.
func DeleteSecret(path, name string) error {
	db, err := openDatabase(path)
	if err != nil {
		return fmt.Errorf("open secrets database: %w", err)
	}
	defer db.Close()
	if err := initialize(db); err != nil {
		return err
	}
	if _, err := db.Exec(`DELETE FROM secrets WHERE name = ?`, name); err != nil {
		return fmt.Errorf("delete secret: %w", err)
	}
	return nil
}

// encryptSecret protects a value with AES-256-GCM and a fresh random nonce.
func encryptSecret(value, key []byte) ([]byte, error) {
	aead, err := newSecretAEAD(key)
	if err != nil {
		return nil, err
	}
	nonce := make([]byte, aead.NonceSize())
	if _, err := io.ReadFull(rand.Reader, nonce); err != nil {
		return nil, fmt.Errorf("create secret nonce: %w", err)
	}
	return aead.Seal(nonce, nonce, value, nil), nil
}

// decryptSecret authenticates and decrypts a value encrypted by encryptSecret.
func decryptSecret(value, key []byte) ([]byte, error) {
	aead, err := newSecretAEAD(key)
	if err != nil {
		return nil, err
	}
	if len(value) < aead.NonceSize() {
		return nil, errors.New("encrypted secret is truncated")
	}
	nonce, ciphertext := value[:aead.NonceSize()], value[aead.NonceSize():]
	plaintext, err := aead.Open(nil, nonce, ciphertext, nil)
	if err != nil {
		return nil, errors.New("invalid encryption key or damaged secret")
	}
	return plaintext, nil
}

// newSecretAEAD creates AES-256-GCM and rejects keys with any other size.
func newSecretAEAD(key []byte) (cipher.AEAD, error) {
	if len(key) != 32 {
		return nil, fmt.Errorf("token encryption key must be exactly 32 bytes (got %d)", len(key))
	}
	block, err := aes.NewCipher(key)
	if err != nil {
		return nil, err
	}
	return cipher.NewGCM(block)
}
