package random

import (
	"crypto/rand"
	"fmt"
	"math/big"
)

const (
	codePool   = "ABCDEFGHIJKLMNPQRSTUVWXYZ0123456789abcdefghijklmnpqrstuvwxyz"
	alphaPool  = "ABCDEFGHIJKLMNPQRSTUVWXYZabcdefghijklmnpqrstuvwxyz"
	numberPool = "0123456789"
)

func RandomCode(size int, alpha bool) (string, error) {
	if !alpha {
		return randomFromPool(size, numberPool)
	}
	return randomFromPool(size, codePool)
}

func RandomAlpha(size int) (string, error) {
	return randomFromPool(size, alphaPool)
}

func RandomNum(size int) (string, error) {
	return randomFromPool(size, numberPool)
}

func randomFromPool(size int, pool string) (string, error) {
	if size < 0 {
		return "", fmt.Errorf("size cannot be negative")
	}
	result := make([]byte, size)
	for index := range result {
		value, err := rand.Int(rand.Reader, big.NewInt(int64(len(pool))))
		if err != nil {
			return "", err
		}
		result[index] = pool[value.Int64()]
	}
	return string(result), nil
}
