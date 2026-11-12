package database

import (
	"crypto/aes"
	"crypto/cipher"
	"crypto/rand"
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"fmt"
	"io"
	"os"
	"strings"
)

const encPrefix = "enc:v2:"

func loadSecretKey(path string) ([]byte, error) {
	if info, err := os.Lstat(path); err == nil {
		if !info.Mode().IsRegular() || info.Mode().Perm()&0077 != 0 {
			return nil, errors.New("secret key must be a private regular file (0600)")
		}
		key, err := os.ReadFile(path)
		if err != nil || len(key) != 32 {
			return nil, errors.New("invalid or unreadable secret key")
		}
		return key, nil
	} else if !os.IsNotExist(err) {
		return nil, err
	}
	key := make([]byte, 32)
	if _, err := io.ReadFull(rand.Reader, key); err != nil {
		return nil, err
	}
	file, err := os.OpenFile(path, os.O_WRONLY|os.O_CREATE|os.O_EXCL, 0600)
	if os.IsExist(err) {
		return loadSecretKey(path)
	}
	if err != nil {
		return nil, err
	}
	_, err = file.Write(key)
	if err == nil {
		err = file.Sync()
	}
	closeErr := file.Close()
	if err != nil {
		return nil, err
	}
	if closeErr != nil {
		return nil, closeErr
	}
	return key, nil
}

// getMachineKey derives a 32-byte master key from local machine/user identifiers.
func getMachineKey() []byte {
	var entropy []byte
	// Try /etc/machine-id
	if mid, err := os.ReadFile("/etc/machine-id"); err == nil && len(mid) > 0 {
		entropy = append(entropy, mid...)
	}
	// Try hostname and user
	if host, err := os.Hostname(); err == nil {
		entropy = append(entropy, []byte(host)...)
	}
	entropy = append(entropy, []byte(os.Getenv("USER"))...)
	entropy = append(entropy, []byte("novacord-salt-2026")...)

	h := sha256.Sum256(entropy)
	return h[:]
}

// encryptSecret uses a random, database-specific key, not public machine identifiers.
func (db *DB) encryptSecret(plaintext string) (string, error) {
	if plaintext == "" {
		return "", nil
	}
	key := db.secretKey
	block, err := aes.NewCipher(key)
	if err != nil {
		return "", fmt.Errorf("cipher init failed: %w", err)
	}

	gcm, err := cipher.NewGCM(block)
	if err != nil {
		return "", fmt.Errorf("gcm init failed: %w", err)
	}

	nonce := make([]byte, gcm.NonceSize())
	if _, err := io.ReadFull(rand.Reader, nonce); err != nil {
		return "", fmt.Errorf("nonce generation failed: %w", err)
	}

	sealed := gcm.Seal(nil, nonce, []byte(plaintext), nil)
	return encPrefix + hex.EncodeToString(nonce) + ":" + hex.EncodeToString(sealed), nil
}

// DecryptSecret decrypts a secret encrypted by EncryptSecret.
// If the string does not have the prefix enc:v1:, it is assumed to be unencrypted legacy text.
func (db *DB) decryptSecret(cipherText string) (string, error) {
	if cipherText == "" || !strings.HasPrefix(cipherText, "enc:") {
		return cipherText, nil
	}
	key := db.secretKey
	prefix := encPrefix
	if strings.HasPrefix(cipherText, "enc:v1:") {
		key = getMachineKey()
		prefix = "enc:v1:"
	}
	if !strings.HasPrefix(cipherText, prefix) {
		return "", errors.New("unsupported secret format")
	}
	payload := strings.TrimPrefix(cipherText, prefix)
	parts := strings.Split(payload, ":")
	if len(parts) != 2 {
		return "", errors.New("invalid ciphertext format")
	}

	nonce, err := hex.DecodeString(parts[0])
	if err != nil {
		return "", fmt.Errorf("invalid nonce: %w", err)
	}

	encrypted, err := hex.DecodeString(parts[1])
	if err != nil {
		return "", fmt.Errorf("invalid encrypted bytes: %w", err)
	}

	block, err := aes.NewCipher(key)
	if err != nil {
		return "", fmt.Errorf("cipher init failed: %w", err)
	}

	gcm, err := cipher.NewGCM(block)
	if err != nil {
		return "", fmt.Errorf("gcm init failed: %w", err)
	}

	if len(nonce) != gcm.NonceSize() {
		return "", errors.New("invalid nonce size")
	}
	plain, err := gcm.Open(nil, nonce, encrypted, nil)
	if err != nil {
		return "", fmt.Errorf("decryption failed: %w", err)
	}

	return string(plain), nil
}
