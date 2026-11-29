// Package hashring simulates a consistent hash ring and records
// each operation as a trace step.
package hashring

import (
	"crypto/sha256"
	"encoding/binary"
)

// position maps s to a point on the ring, in the range [0, 2^32).
// It uses the first 4 bytes of SHA-256 for an even, deterministic spread.
func position(s string) uint32 {
	sum := sha256.Sum256([]byte(s))
	return binary.BigEndian.Uint32(sum[:4])
}
