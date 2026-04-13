package tunnelx

import (
	"crypto/rand"
	"encoding/hex"
)

func newTunnelID() string {
	buf := make([]byte, 8)
	_, _ = rand.Read(buf)
	return hex.EncodeToString(buf)
}
