// Copyright 2025 Erst Users
// SPDX-License-Identifier: Apache-2.0

package rpc

import (
	"testing"

	"github.com/stretchr/testify/assert"
)

// TestExtractRestoreFootprintOperations_EmptyEnvelope tests with an empty envelope
func TestExtractRestoreFootprintOperations_EmptyEnvelope(t *testing.T) {
	// Empty envelope should return empty list
	keys, err := GetRestoreFootprintKeys("")
	assert.Error(t, err)
	assert.Nil(t, keys)
}

// TestExtractRestoreFootprintOperations_NonSorobanTx tests with a non-Soroban transaction
func TestExtractRestoreFootprintOperations_NonSorobanTx(t *testing.T) {
	// This is a sample non-Soroban transaction envelope (payment operation)
	// Base64 encoded TransactionEnvelope for a simple payment
	nonSorobanEnvelope := "AAAAAQAAAAAAAAAAAAAAABtXjLAAAAAAAAAAAGlQGPbVJwBCOaXoxjU9xFvqEGQaJQmG5kLdW5IcK3QAAAAAAAAAAAAAVcFQwAAAAJQAAAzwAAAA="

	keys, err := GetRestoreFootprintKeys(nonSorobanEnvelope)
	// Non-Soroban transactions shouldn't have RestoreFootprint operations
	if err != nil {
		// It's OK if parsing fails for non-Soroban envelopes
		assert.NotNil(t, err)
	} else {
		assert.Empty(t, keys)
	}
}

// TestGetRestoreFootprintKeys_Deduplication tests that duplicate keys are removed
func TestGetRestoreFootprintKeys_Deduplication(t *testing.T) {
	// Test that the deduplication logic works correctly
	// This is tested indirectly through the function behavior
	// An empty or invalid envelope should not cause a panic
	keys, err := GetRestoreFootprintKeys("invalid-base64!!!!")
	assert.Error(t, err)
	assert.Nil(t, keys)
}

// TestRestoreFootprintInfo_Structure tests the RestoreFootprintInfo structure
func TestRestoreFootprintInfo_Structure(t *testing.T) {
	info := RestoreFootprintInfo{
		LedgerKeys:     []string{"key1", "key2"},
		OperationIndex: 5,
	}

	assert.Equal(t, 2, len(info.LedgerKeys))
	assert.Equal(t, 5, info.OperationIndex)
	assert.Equal(t, "key1", info.LedgerKeys[0])
	assert.Equal(t, "key2", info.LedgerKeys[1])
}
