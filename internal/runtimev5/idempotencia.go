package runtimev5

import (
	"crypto/sha256"
	"encoding/hex"
)

// Chave devolve sha256(run_id:node_id:contract_version:input_ir_digest) em hexadecimal.
func Chave(runID, nodeID, contrato, digestEntrada string) string {
	soma := sha256.Sum256([]byte(runID + ":" + nodeID + ":" + contrato + ":" + digestEntrada))
	return hex.EncodeToString(soma[:])
}
