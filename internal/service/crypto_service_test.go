package service

import "testing"

func TestEncryptDecryptSecretRoundTrip(t *testing.T) {
	t.Parallel()
	secret := "0123456789abcdef0123456789abcdef"
	cipherText, err := EncryptSecret("sk-test-123", secret)
	if err != nil {
		t.Fatalf("EncryptSecret error: %v", err)
	}
	if cipherText == "sk-test-123" {
		t.Fatalf("cipherText leaked plaintext")
	}
	plain, err := DecryptSecret(cipherText, secret)
	if err != nil {
		t.Fatalf("DecryptSecret error: %v", err)
	}
	if plain != "sk-test-123" {
		t.Fatalf("DecryptSecret = %q, want %q", plain, "sk-test-123")
	}
}

func TestEncryptSecretRejectsShortSecret(t *testing.T) {
	t.Parallel()
	if _, err := EncryptSecret("sk-test-123", "short"); err == nil {
		t.Fatalf("expected error for short secret")
	}
}
