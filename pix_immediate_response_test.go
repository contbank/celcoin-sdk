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

func TestPixMerchant_CategoriaNumeroOuTexto(t *testing.T) {
	var m PixMerchant
	assert.NoError(t, json.Unmarshal([]byte(`{"postalCode":"1","city":"B","merchantCategoryCode":0,"name":"N"}`), &m))
	assert.Equal(t, "0", m.MerchantCategoryCode)
	assert.Equal(t, "B", m.City)

	var t2 PixMerchant
	assert.NoError(t, json.Unmarshal([]byte(`{"postalCode":"1","city":"B","merchantCategoryCode":"5812","name":"N"}`), &t2))
	assert.Equal(t, "5812", t2.MerchantCategoryCode)

	var t3 PixMerchant
	assert.NoError(t, json.Unmarshal([]byte(`{"postalCode":"1","city":"B","name":"N"}`), &t3))
	assert.Equal(t, "", t3.MerchantCategoryCode)

	var r PixCashInImmediateResponse
	assert.NoError(t, json.Unmarshal([]byte(`{"location":{"merchant":{"postalCode":"1","city":"B","merchantCategoryCode":0,"name":"N"},"type":"COB","locationId":"4001492060"},"debtor":{"cnpj":null},"amount":{"original":10.0,"changeType":0},"createAt":"2026-12-09T21:23:29.2287894+00:00"}`), &r))
	assert.Equal(t, "COB", r.Location.Type)
}
