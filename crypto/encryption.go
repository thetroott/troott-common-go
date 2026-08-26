package crypto

import (
	"crypto/aes"
	"crypto/cipher"
	cryptorand "crypto/rand"
	"crypto/sha512"
	"encoding/base64"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"io"

	"golang.org/x/crypto/pbkdf2"
)

const (
	keyLength  = 32
	iterations = 100000
)

type Result struct {
	Error   bool   `json:"error"`
	Message string `json:"message"`
	Code    int    `json:"code,omitempty"`
	Salt    string `json:"salt,omitempty"`
	AuthTag string `json:"authTag,omitempty"`
	Vector  string `json:"vector"`
	Data    any    `json:"data"`
}

type DecryptGCM2DTO struct {
	Encrypted string `json:"encrypted"`
	Salt      string `json:"salt"`
	Vector    string `json:"vector"`
	AuthTag   string `json:"authTag"`
	Password  string `json:"password"`
}

func DeriveKeyFromPassword(password string) []byte {
	digest := sha512.Sum512([]byte(password))
	encoded := hex.EncodeToString(digest[:])
	return []byte(encoded[:keyLength])
}

func DeriveKeyFromPasswordWithSalt(password string, salt []byte) []byte {
	return pbkdf2.Key([]byte(password), salt, iterations, keyLength, sha512.New)
}

func EncryptAESGCM(data any, password string) Result {
	plain, err := stringify(data)
	if err != nil {
		return failed("could not encrypt data")
	}
	block, err := aes.NewCipher(DeriveKeyFromPassword(password))
	if err != nil {
		return failed("could not encrypt data")
	}
	iv := make([]byte, aes.BlockSize)
	if _, err := io.ReadFull(cryptorand.Reader, iv); err != nil {
		return failed("could not encrypt data")
	}
	padded := pkcs7Pad([]byte(plain), aes.BlockSize)
	encrypted := make([]byte, len(padded))
	cipher.NewCBCEncrypter(block, iv).CryptBlocks(encrypted, padded)
	return Result{Message: "encryption successful", Vector: hex.EncodeToString(iv), Data: hex.EncodeToString(encrypted)}
}

func DecryptAESGCM(encrypted string, vector string, password string) Result {
	iv, err := hex.DecodeString(vector)
	if err != nil {
		return failed("could not decrypt data")
	}
	payload, err := hex.DecodeString(encrypted)
	if err != nil || len(payload)%aes.BlockSize != 0 || len(iv) != aes.BlockSize {
		return failed("could not decrypt data")
	}
	block, err := aes.NewCipher(DeriveKeyFromPassword(password))
	if err != nil {
		return failed("could not decrypt data")
	}
	decrypted := make([]byte, len(payload))
	cipher.NewCBCDecrypter(block, iv).CryptBlocks(decrypted, payload)
	decrypted, err = pkcs7Unpad(decrypted, aes.BlockSize)
	if err != nil {
		return failed("could not decrypt data")
	}
	return Result{Message: "decryption successful", Vector: vector, Data: string(decrypted)}
}

func EncryptAESGCM2(data any, password string) Result {
	plain, err := stringify(data)
	if err != nil {
		return failed("could not encrypt data")
	}
	salt := make([]byte, 16)
	iv := make([]byte, 12)
	if _, err := io.ReadFull(cryptorand.Reader, salt); err != nil {
		return failed("could not encrypt data")
	}
	if _, err := io.ReadFull(cryptorand.Reader, iv); err != nil {
		return failed("could not encrypt data")
	}
	block, err := aes.NewCipher(DeriveKeyFromPasswordWithSalt(password, salt))
	if err != nil {
		return failed("could not encrypt data")
	}
	gcm, err := cipher.NewGCM(block)
	if err != nil {
		return failed("could not encrypt data")
	}
	sealed := gcm.Seal(nil, iv, []byte(plain), nil)
	tagSize := gcm.Overhead()
	ciphertext, tag := sealed[:len(sealed)-tagSize], sealed[len(sealed)-tagSize:]
	return Result{Message: "encryption successful", Salt: base64.StdEncoding.EncodeToString(salt), Vector: base64.StdEncoding.EncodeToString(iv), AuthTag: base64.StdEncoding.EncodeToString(tag), Data: base64.StdEncoding.EncodeToString(ciphertext)}
}

func DecryptAESGCM2(data DecryptGCM2DTO) Result {
	salt, err := base64.StdEncoding.DecodeString(data.Salt)
	if err != nil {
		return failed("could not decrypt data")
	}
	iv, err := base64.StdEncoding.DecodeString(data.Vector)
	if err != nil {
		return failed("could not decrypt data")
	}
	ciphertext, err := base64.StdEncoding.DecodeString(data.Encrypted)
	if err != nil {
		return failed("could not decrypt data")
	}
	tag, err := base64.StdEncoding.DecodeString(data.AuthTag)
	if err != nil {
		return failed("could not decrypt data")
	}
	block, err := aes.NewCipher(DeriveKeyFromPasswordWithSalt(data.Password, salt))
	if err != nil {
		return failed("could not decrypt data")
	}
	gcm, err := cipher.NewGCM(block)
	if err != nil {
		return failed("could not decrypt data")
	}
	plain, err := gcm.Open(nil, iv, append(ciphertext, tag...), nil)
	if err != nil {
		return failed("could not decrypt data")
	}
	return Result{Message: "decryption successful", Salt: data.Salt, Vector: data.Vector, AuthTag: data.AuthTag, Data: string(plain)}
}

func stringify(data any) (string, error) {
	if value, ok := data.(string); ok {
		return value, nil
	}
	encoded, err := json.Marshal(data)
	return string(encoded), err
}

func failed(message string) Result {
	return Result{Error: true, Message: message, Data: nil}
}

func pkcs7Pad(data []byte, blockSize int) []byte {
	padding := blockSize - len(data)%blockSize
	return append(data, bytesRepeat(byte(padding), padding)...)
}

func pkcs7Unpad(data []byte, blockSize int) ([]byte, error) {
	if len(data) == 0 || len(data)%blockSize != 0 {
		return nil, fmt.Errorf("invalid padding")
	}
	padding := int(data[len(data)-1])
	if padding == 0 || padding > blockSize || padding > len(data) {
		return nil, fmt.Errorf("invalid padding")
	}
	for _, value := range data[len(data)-padding:] {
		if int(value) != padding {
			return nil, fmt.Errorf("invalid padding")
		}
	}
	return data[:len(data)-padding], nil
}

func bytesRepeat(value byte, count int) []byte {
	result := make([]byte, count)
	for index := range result {
		result[index] = value
	}
	return result
}
