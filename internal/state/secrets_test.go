package state

import "testing"

// TestSecretEncryptionAuthenticatesCiphertext verifies AES-GCM round trips and tamper detection.
func TestSecretEncryptionAuthenticatesCiphertext(t *testing.T) {
	key := []byte("0123456789abcdef0123456789abcdef")
	ciphertext, err := encryptSecret([]byte("test-token"), key)
	if err != nil {
		t.Fatal(err)
	}
	plaintext, err := decryptSecret(ciphertext, key)
	if err != nil {
		t.Fatal(err)
	}
	if string(plaintext) != "test-token" {
		t.Fatalf("decrypted value = %q, want test-token", plaintext)
	}
	ciphertext[len(ciphertext)-1] ^= 0xff
	if _, err := decryptSecret(ciphertext, key); err == nil {
		t.Fatal("tampered ciphertext decrypted without an error")
	}
}

// TestSecretDatabaseCRUD checks encrypted secret storage using an isolated database.
func TestSecretDatabaseCRUD(t *testing.T) {
	path := t.TempDir() + "/state.db"
	key := []byte("0123456789abcdef0123456789abcdef")
	if err := SetSecret(path, "token", "private-value", key); err != nil {
		t.Fatal(err)
	}
	value, found, err := GetSecret(path, "token", key)
	if err != nil {
		t.Fatal(err)
	}
	if !found || value != "private-value" {
		t.Fatalf("GetSecret() = (%q, %t), want (private-value, true)", value, found)
	}
	if err := DeleteSecret(path, "token"); err != nil {
		t.Fatal(err)
	}
	value, found, err = GetSecret(path, "token", key)
	if err != nil {
		t.Fatal(err)
	}
	if found || value != "" {
		t.Fatalf("after delete GetSecret() = (%q, %t), want empty and false", value, found)
	}
}

// TestSecretRejectsNonAES256Keys ensures key length is strictly enforced.
func TestSecretRejectsNonAES256Keys(t *testing.T) {
	if _, err := encryptSecret([]byte("value"), []byte("short")); err == nil {
		t.Fatal("encryptSecret accepted a key shorter than 32 bytes")
	}
}
