// Copyright 2025 Erst Users
// SPDX-License-Identifier: Apache-2.0

package rpc

import (
	"encoding/base64"

	"github.com/dotandev/hintents/internal/errors"
	"github.com/stellar/go-stellar-sdk/xdr"
)

// RestoreFootprintInfo contains information about a RestoreFootprint operation
type RestoreFootprintInfo struct {
	// The ledger keys that need to be restored
	LedgerKeys []string
	// The operation index in the transaction
	OperationIndex int
}

// ExtractRestoreFootprintOperations extracts RestoreFootprint operations from a transaction envelope
// and returns information about the ledger keys that need to be restored
func ExtractRestoreFootprintOperations(envelopeXdr string) ([]RestoreFootprintInfo, error) {
	// Decode the envelope XDR
	envBytes, err := base64.StdEncoding.DecodeString(envelopeXdr)
	if err != nil {
		return nil, errors.WrapUnmarshalFailed(err, "envelope base64")
	}

	var envelope xdr.TransactionEnvelope
	if err := xdr.SafeUnmarshal(envBytes, &envelope); err != nil {
		return nil, errors.WrapUnmarshalFailed(err, "TransactionEnvelope")
	}

	// Extract operations from the envelope
	operations := extractOperationsFromEnvelope(envelope)

	var restoreInfos []RestoreFootprintInfo
	for opIndex, op := range operations {
		if op.Body.Type == xdr.OperationTypeRestoreFootprint {
			// Extract the footprint from the RestoreFootprintOp
			restoreOp := op.Body.RestoreFootprintOp
			if restoreOp == nil {
				continue
			}

			// Extract ledger keys from the footprint
			// RestoreFootprintOp contains SorobanTransactionDataExt which has the footprint
			if restoreOp.Ext != nil {
				ledgerKeys := extractLedgerKeysFromFootprint(*restoreOp.Ext)
				restoreInfos = append(restoreInfos, RestoreFootprintInfo{
					LedgerKeys:     ledgerKeys,
					OperationIndex: opIndex,
				})
			}
		}
	}

	return restoreInfos, nil
}

// extractOperationsFromEnvelope extracts all operations from a transaction envelope
func extractOperationsFromEnvelope(envelope xdr.TransactionEnvelope) []xdr.Operation {
	switch envelope.Type {
	case xdr.EnvelopeTypeEnvelopeTypeTx:
		return envelope.V1.Tx.Operations
	case xdr.EnvelopeTypeEnvelopeTypeTxV0:
		return envelope.V0.Tx.Operations
	case xdr.EnvelopeTypeEnvelopeTypeTxFeeBump:
		return envelope.FeeBump.Tx.InnerTx.V1.Tx.Operations
	}
	return nil
}

// extractLedgerKeysFromFootprint extracts ledger keys from a SorobanTransactionDataExt
// which contains the footprint for RestoreFootprint operations
func extractLedgerKeysFromFootprint(ext xdr.SorobanTransactionDataExt) []string {
	var keys []string

	switch ext.Type {
	case xdr.SorobanTransactionDataExtTypeSorobanTransactionDataExtV0:
		v0 := ext.V0
		if v0 == nil {
			return nil
		}
		// Extract read-write footprint (keys that will be restored)
		for _, key := range v0.ResourceConfig.Footprint.ReadWrite {
			keyB64, err := encodeLedgerKey(&key)
			if err == nil {
				keys = append(keys, keyB64)
			}
		}
		// Also include read-only footprint
		for _, key := range v0.ResourceConfig.Footprint.ReadOnly {
			keyB64, err := encodeLedgerKey(&key)
			if err == nil {
				keys = append(keys, keyB64)
			}
		}
	}

	return keys
}

// encodeLedgerKey encodes a ledger key to base64 XDR
func encodeLedgerKey(key *xdr.LedgerKey) (string, error) {
	if key == nil {
		return "", errors.WrapMarshalFailed(nil, "nil ledger key")
	}
	xdrBytes, err := key.MarshalBinary()
	if err != nil {
		return "", errors.WrapMarshalFailed(err)
	}
	return base64.StdEncoding.EncodeToString(xdrBytes), nil
}

// GetRestoreFootprintKeys extracts all ledger keys that need to be restored from a transaction envelope
// This is useful for ensuring the simulation has access to the necessary state
func GetRestoreFootprintKeys(envelopeXdr string) ([]string, error) {
	restoreInfos, err := ExtractRestoreFootprintOperations(envelopeXdr)
	if err != nil {
		return nil, err
	}

	var allKeys []string
	seen := make(map[string]bool)

	for _, info := range restoreInfos {
		for _, key := range info.LedgerKeys {
			if !seen[key] {
				seen[key] = true
				allKeys = append(allKeys, key)
			}
		}
	}

	return allKeys, nil
}
