package terminalx

import (
	"crypto/rand"
	"encoding/hex"
)

func newSessionID() string {
	buf := make([]byte, 8)
	_, _ = rand.Read(buf)
	return hex.EncodeToString(buf)
}
