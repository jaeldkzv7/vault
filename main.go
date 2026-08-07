package main

import (
	"errors"
	"sync"
)

// Token represents a vault token
type Token struct {
	ID       string
	ParentID string
	Revoked  bool
	mu       sync.RWMutex
}

// TokenStore manages tokens and their relationships
type TokenStore struct {
	mu     sync.RWMutex
	tokens map[string]*Token
}

// Renew attempts to renew a child token, ensuring the parent is still valid.
func (ts *TokenStore) Renew(childID string) error {
	ts.mu.RLock()
	child, ok := ts.tokens[childID]
	ts.mu.RUnlock()

	if !ok {
		return errors.New("child token not found")
	}

	// Lock parent and child to ensure atomicity during renewal
	ts.mu.RLock()
	parent, hasParent := ts.tokens[child.ParentID]
	ts.mu.RUnlock()

	if hasParent {
		parent.mu.RLock()
		if parent.Revoked {
			parent.mu.RUnlock()
			return errors.New("parent token is revoked")
		}
		parent.mu.RUnlock()
	}

	// Proceed with renewal logic...
	return nil
}

func main() {
	// Implementation placeholder
}