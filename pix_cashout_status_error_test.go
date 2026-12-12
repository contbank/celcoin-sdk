package celcoin

import (
	"encoding/json"
	"testing"

	"github.com/stretchr/testify/assert"
)

// Resposta real da Celcoin para um Pix enviado a um QR Code cancelado: o erro vem em body.error com errorCode e message.
func TestPixCashoutStatusDecodesBodyError(t *testing.T) {
	raw := `{"status":"ERROR","version":"1.0.0","body":{"id":"98e3cc02","clientCode":"5892d418","endToEndId":"E1",` +
		`"error":{"errorCode":"BE17","message":"Creditor or Ultimate Creditor identification code missing or invalid"}}}`

	var resp PixCashoutStatusTransactionResponse
	assert.NoError(t, json.Unmarshal([]byte(raw), &resp))

	assert.Equal(t, "ERROR", resp.Status)
	if assert.NotNil(t, resp.Body.Error) {
		assert.Equal(t, "BE17", resp.Body.Error.ErrorCode)
		assert.Equal(t, "Creditor or Ultimate Creditor identification code missing or invalid", resp.Body.Error.Message)
	}
}
