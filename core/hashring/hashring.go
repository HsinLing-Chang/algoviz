// Package hashring simulates a consistent hash ring and records
// each operation as a trace step.
package hashring

import (
	"cmp"
	"crypto/sha256"
	"encoding/binary"
	"fmt"
	"slices"
)

// node is a single point on the ring.
type node struct {
	name string
	pos  uint32
}

// Ring is a consistent hash ring. The zero value is an empty ring ready to use.
type Ring struct {
	nodes []node // sorted by pos
}

// AddNode places the node called name on the ring.
// It returns an error if the node already exists or if its position
// collides with another node.
func (r *Ring) AddNode(name string) error {
	n := node{
		name: name,
		pos:  position(name),
	}
	i, found := slices.BinarySearchFunc(r.nodes, n.pos, comparePos)
	if found {
		existing := r.nodes[i]
		if existing.name == name {
			return fmt.Errorf("node %q already exists", name)
		}
		return fmt.Errorf("hash collision: %q and %q both map to position %d",
			existing.name, name, n.pos)
	}
	r.nodes = slices.Insert(r.nodes, i, n)

	return nil
}

// comparePos orders a node against a ring position, for binary search.
func comparePos(n node, p uint32) int {
	return cmp.Compare(n.pos, p)
}

// position maps s to a point on the ring, in the range [0, 2^32).
// It uses the first 4 bytes of SHA-256 for an even, deterministic spread.
func position(s string) uint32 {
	sum := sha256.Sum256([]byte(s))
	return binary.BigEndian.Uint32(sum[:4])
}
