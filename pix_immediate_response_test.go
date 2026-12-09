package celcoin

import (
	"encoding/json"
	"testing"

	"github.com/stretchr/testify/assert"
)

// A Celcoin devolve amount.original como número no Pix imediato.
func TestPixCashInImmediateResponse_AmountNumero(t *testing.T) {
	var r PixCashInImmediateResponse
	err := json.Unmarshal([]byte(`{"transactionId":1,"status":"ACTIVE","amount":{"original":10.5,"changeType":0}}`), &r)
	assert.NoError(t, err)
	assert.Equal(t, 10.5, *r.Amount.Original)
}
