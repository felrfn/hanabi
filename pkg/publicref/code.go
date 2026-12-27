package publicref

import (
	"crypto/rand"
	"errors"
	"math/big"
	"strings"
)

const Alphabet = "0123456789abcdefghjkmnpqrstvwxyz"

var errInvalid = errors.New("invalid public reference code")

func Generate() (string, error) {
	buf := make([]byte, 0, 10)
	max := big.NewInt(int64(len(Alphabet)))
	for i := 0; i < 10; i++ {
		n, err := rand.Int(rand.Reader, max)
		if err != nil {
			return "", err
		}
		buf = append(buf, Alphabet[n.Int64()])
	}
	return string(buf[:5]) + "-" + string(buf[5:]), nil
}

func Normalize(input string) (string, error) {
	var b strings.Builder
	for _, r := range strings.ToLower(strings.TrimSpace(input)) {
		if r == '-' || r == ' ' {
			continue
		}
		b.WriteRune(r)
	}
	raw := b.String()
	if len(raw) != 10 {
		return "", errInvalid
	}
	for _, r := range raw {
		if !strings.ContainsRune(Alphabet, r) {
			return "", errInvalid
		}
	}
	return raw[:5] + "-" + raw[5:], nil
}
