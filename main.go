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
	defer ts.mu.RUnlock()

	child, ok := ts.tokens[childID]
	if !ok {
		return errors.New("child token not found")
	}

	if child.ParentID != "" {
		parent, hasParent := ts.tokens[child.ParentID]
		if !hasParent {
			return errors.New("parent token not found")
		}

		parent.mu.RLock()
		defer parent.mu.RUnlock()

		if parent.Revoked {
			return errors.New("parent token is revoked")
		}
	}

	child.mu.Lock()
	defer child.mu.Unlock()

	if child.Revoked {
		return errors.New("child token is revoked")
	}

	// Proceed with renewal logic...
	return nil
}

func main() {
	// Implementation placeholder
}
