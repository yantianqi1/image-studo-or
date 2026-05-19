package service

import (
	"crypto/aes"
	"crypto/cipher"
	"crypto/rand"
	"crypto/sha256"
	"encoding/base64"
	"errors"
	"io"
	"strings"
)

const minAppSecretLength = 32

func EncryptSecret(plain string, appSecret string) (string, error) {
	if len(appSecret) < minAppSecretLength {
		return "", NewAppError(500, "SERVER_ERROR", "APP_SECRET is too short")
	}
	block, err := aes.NewCipher(deriveKey(appSecret))
	if err != nil {
		return "", err
	}
	gcm, err := cipher.NewGCM(block)
	if err != nil {
		return "", err
	}
	nonce := make([]byte, gcm.NonceSize())
	if _, err := io.ReadFull(rand.Reader, nonce); err != nil {
		return "", err
	}
	cipherText := gcm.Seal(nil, nonce, []byte(plain), nil)
	return base64.StdEncoding.EncodeToString(nonce) + ":" + base64.StdEncoding.EncodeToString(cipherText), nil
}

func DecryptSecret(cipherText string, appSecret string) (string, error) {
	if len(appSecret) < minAppSecretLength {
		return "", NewAppError(500, "SERVER_ERROR", "APP_SECRET is too short")
	}
	parts := strings.Split(cipherText, ":")
	if len(parts) != 2 {
		return "", errors.New("invalid ciphertext")
	}
	nonce, err := base64.StdEncoding.DecodeString(parts[0])
	if err != nil {
		return "", err
	}
	data, err := base64.StdEncoding.DecodeString(parts[1])
	if err != nil {
		return "", err
	}
	block, err := aes.NewCipher(deriveKey(appSecret))
	if err != nil {
		return "", err
	}
	gcm, err := cipher.NewGCM(block)
	if err != nil {
		return "", err
	}
	plain, err := gcm.Open(nil, nonce, data, nil)
	if err != nil {
		return "", err
	}
	return string(plain), nil
}

func deriveKey(secret string) []byte {
	sum := sha256.Sum256([]byte(secret))
	return sum[:]
}
