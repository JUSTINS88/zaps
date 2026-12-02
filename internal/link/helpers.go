package link

import (
	"crypto/rand"
	"math/big"
)

const slugCharset = "abcdefghijklmnopqrstuvwxyzABCDEFGHIJKLMNOPQRSTUVWXYZ0123456789"

func GenerateRandomSlug() (string, error) {
	res := make([]byte, 7)
	for i := range res {
		num, err := rand.Int(rand.Reader, big.NewInt(int64(len(slugCharset))))
		if err != nil {
			return "", err
		}
		res[i] = slugCharset[num.Int64()]
	}
	return string(res), nil
}
