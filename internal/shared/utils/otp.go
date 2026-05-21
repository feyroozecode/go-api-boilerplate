package utils

import (
	crand "crypto/rand"
	"math/big"
)

func GenerateOTP(length int) (string, error) {
	code := ""
	for i := 0; i < length; i++ {
		n, err := crand.Int(crand.Reader, big.NewInt(10))
		if err != nil {
			return "", err
		}
		code += n.String()
	}
	return code, nil
}
