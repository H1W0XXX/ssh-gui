package security

import (
	"crypto/rand"
	"encoding/hex"
)

func NewToken() string {
	buf := make([]byte, 16)
	_, _ = rand.Read(buf)
	return hex.EncodeToString(buf)
}
