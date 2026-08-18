package utils

import (
	"bytes"
	"crypto/aes"
	"crypto/cipher"
	"crypto/rand"
	"crypto/sha256"
	"crypto/subtle"
	"encoding/hex"
	"errors"
	"io"
)

func Encrypt(data string, key string) (string, error) {

	block, err := aes.NewCipher([]byte(key))

	if err != nil {
		return "", err
	}

	padding := aes.BlockSize - len([]byte(data))%aes.BlockSize
	padtext := append([]byte(data), bytes.Repeat([]byte{byte(padding)}, padding)...)

	ciphertext := make([]byte, aes.BlockSize+len(padtext))
	iv := ciphertext[:aes.BlockSize]
	if _, err := io.ReadFull(rand.Reader, iv); err != nil {
		return "", err
	}

	mode := cipher.NewCBCEncrypter(block, iv)
	mode.CryptBlocks(ciphertext[aes.BlockSize:], padtext)

	if err != nil {

		return "", err
	}

	return string(ciphertext), nil

}

func Decrypt(data string, key string) (string, error) {

	block, err := aes.NewCipher([]byte(key))
	if err != nil {
		return "", err
	}

	if len(data) < aes.BlockSize {
		return "", errors.New("ciphertext too short")
	}

	iv := []byte(data[:aes.BlockSize])
	ciphertext := []byte(data[aes.BlockSize:])

	mode := cipher.NewCBCDecrypter(block, iv)
	mode.CryptBlocks(ciphertext, ciphertext)

	padding := int(ciphertext[len(ciphertext)-1])
	return string(ciphertext[:len(ciphertext)-padding]), nil

}

func Hash(refreshToken string) (string, error) {
	hasher := sha256.New()
	hasher.Write([]byte(refreshToken))
	// Returns a fixed 64-character hex string
	return hex.EncodeToString(hasher.Sum(nil)), nil
}

func CheckHash(sessionToken, Tokenhash string) bool {
	hasher := sha256.New()
	hasher.Write([]byte(sessionToken))
	currentHash := hex.EncodeToString(hasher.Sum(nil))

	// Constant-time comparison prevents timing attacks
	return subtle.ConstantTimeCompare([]byte(Tokenhash), []byte(currentHash)) == 1
}
