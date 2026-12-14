package workspace

import (
	"crypto/rand"
	"encoding/hex"
)

// NewID returns a random ID with the given prefix, such as "req" or "col".
func NewID(prefix string) string {
	var b [9]byte
	if _, err := rand.Read(b[:]); err != nil {
		panic("workspace: crypto/rand unavailable: " + err.Error())
	}
	return prefix + "_" + hex.EncodeToString(b[:])
}
