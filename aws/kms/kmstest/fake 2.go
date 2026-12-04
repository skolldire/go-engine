// Package kmstest provides configurable doubles for kms tests.
package kmstest

import (
	"context"
)

// Cipher delegates operations to the callbacks configured by the test.
type Cipher struct {
	EncryptFunc func(ctx context.Context, plaintext []byte, encryptionContext map[string]string) ([]byte, error)
	DecryptFunc func(ctx context.Context, ciphertext []byte, encryptionContext map[string]string) ([]byte, error)
}

// Encrypt calls the configured function.
func (f Cipher) Encrypt(ctx context.Context, plaintext []byte, encryptionContext map[string]string) ([]byte, error) {
	return f.EncryptFunc(ctx, plaintext, encryptionContext)
}

// Decrypt calls the configured function.
func (f Cipher) Decrypt(ctx context.Context, ciphertext []byte, encryptionContext map[string]string) ([]byte, error) {
	return f.DecryptFunc(ctx, ciphertext, encryptionContext)
}
