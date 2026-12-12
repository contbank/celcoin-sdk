package celcoin

import (
	"context"
	"encoding/json"
	"io/ioutil"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func newStaticPix(t *testing.T, h http.HandlerFunc) (*Pix, func()) {
	srv := httptest.NewServer(h)
	return NewPix(srv.Client(), Session{APIEndpoint: srv.URL}), srv.Close
}

func staticMerchant() PixMerchant {
	return PixMerchant{PostalCode: "01201005", City: "Sao Paulo", Name: "BPO Suite"}
}

func TestPixCashInStatic_SemValorNaoEnviaAmountEUsaMCCPadrao(t *testing.T) {
	var got map[string]interface{}
	p, closeSrv := newStaticPix(t, func(w http.ResponseWriter, r *http.Request) {
		assert.Equal(t, http.MethodPost, r.Method)
		assert.Equal(t, "/pix/v1/brcode/static", r.URL.Path)
		b, _ := ioutil.ReadAll(r.Body)
		require.NoError(t, json.Unmarshal(b, &got))
		_, _ = w.Write([]byte(`{"transactionId":40000050786,"emvqrcps":"0002","transactionIdentification":"6b1d4e3001662572ffcff2cd"}`))
	})
	defer closeSrv()

	resp, err := p.PixCashInStatic(context.Background(), PixCashInStaticRequest{
		Key:                       "chave",
		TransactionIdentification: "6b1d4e3001662572ffcff2cd",
		Merchant:                  staticMerchant(),
	})

	require.NoError(t, err)
	assert.Equal(t, 40000050786, resp.TransactionId)
	_, temAmount := got["amount"]
	assert.False(t, temAmount, "QR de valor aberto não deve enviar amount")
	assert.Equal(t, "5651", got["merchant"].(map[string]interface{})["merchantCategoryCode"])
}

func TestPixCashInStatic_ComValorEnviaAmount(t *testing.T) {
	var got map[string]interface{}
	p, closeSrv := newStaticPix(t, func(w http.ResponseWriter, r *http.Request) {
		b, _ := ioutil.ReadAll(r.Body)
		require.NoError(t, json.Unmarshal(b, &got))
		_, _ = w.Write([]byte(`{"transactionId":1,"emvqrcps":"0002","transactionIdentification":"abc"}`))
	})
	defer closeSrv()

	_, err := p.PixCashInStatic(context.Background(), PixCashInStaticRequest{
		Key: "chave", Amount: 5, TransactionIdentification: "abc", Merchant: staticMerchant(),
	})

	require.NoError(t, err)
	assert.Equal(t, float64(5), got["amount"])
}

func TestPixCashInStatic_ValidaIdentificadorEValor(t *testing.T) {
	p, closeSrv := newStaticPix(t, func(w http.ResponseWriter, r *http.Request) {
		t.Fatal("não deveria chamar a Celcoin com request inválido")
	})
	defer closeSrv()

	casos := map[string]PixCashInStaticRequest{
		"identificador com 26 caracteres": {Key: "k", TransactionIdentification: strings.Repeat("a", 26), Merchant: staticMerchant()},
		"identificador não alfanumérico":  {Key: "k", TransactionIdentification: "abc-123", Merchant: staticMerchant()},
		"valor negativo":                  {Key: "k", Amount: -1, Merchant: staticMerchant()},
		"sem chave":                       {TransactionIdentification: "abc", Merchant: staticMerchant()},
	}
	for nome, req := range casos {
		_, err := p.PixCashInStatic(context.Background(), req)
		assert.Error(t, err, nome)
	}
}

func TestGetPixCashInStatic(t *testing.T) {
	p, closeSrv := newStaticPix(t, func(w http.ResponseWriter, r *http.Request) {
		assert.Equal(t, http.MethodGet, r.Method)
		assert.Equal(t, "/pix/v1/brcode/static/40000050786", r.URL.Path)
		_, _ = w.Write([]byte(`{"merchantAccountInformation":{"key":"chave","additionalInformation":null},"merchantCategoryCode":0,` +
			`"transactionCurrency":986,"transactionAmount":0,"countryCode":"BR","merchantName":"BPO Suite","postalCode":"01201005","emvqrcps":"0002"}`))
	})
	defer closeSrv()

	resp, err := p.GetPixCashInStatic(context.Background(), 40000050786)

	require.NoError(t, err)
	assert.Equal(t, "chave", resp.MerchantAccountInformation.Key)
	assert.Equal(t, float64(0), resp.TransactionAmount)
	assert.Equal(t, "0002", resp.EMVQRCode)
}

func TestGetPixCashInStaticImage(t *testing.T) {
	p, closeSrv := newStaticPix(t, func(w http.ResponseWriter, r *http.Request) {
		assert.Equal(t, "/pix/v1/brcode/static/40000050786/base64", r.URL.Path)
		assert.Equal(t, "PNG", r.URL.Query().Get("imageType"))
		assert.Equal(t, "8", r.URL.Query().Get("pixelsPerModule"))
		_, _ = w.Write([]byte(`{"status":0,"base64image":"iVBORw0KGgo="}`))
	})
	defer closeSrv()

	resp, err := p.GetPixCashInStaticImage(context.Background(), 40000050786, 8)

	require.NoError(t, err)
	assert.Equal(t, "iVBORw0KGgo=", resp.Base64Image)
}

func TestGetPixCashInStaticImage_SemPixelsPorModuloNaoEnviaQuery(t *testing.T) {
	p, closeSrv := newStaticPix(t, func(w http.ResponseWriter, r *http.Request) {
		assert.Empty(t, r.URL.Query().Get("pixelsPerModule"))
		_, _ = w.Write([]byte(`{"status":0,"base64image":"x"}`))
	})
	defer closeSrv()

	_, err := p.GetPixCashInStaticImage(context.Background(), 1, 0)
	require.NoError(t, err)
}

func TestDeletePixCashInStatic(t *testing.T) {
	p, closeSrv := newStaticPix(t, func(w http.ResponseWriter, r *http.Request) {
		assert.Equal(t, http.MethodDelete, r.Method)
		assert.Equal(t, "/pix/v1/brcode/static/45854857", r.URL.Path)
		_, _ = w.Write([]byte(`{"transactionId":45854857,"status":200,"message":"success"}`))
	})
	defer closeSrv()

	resp, err := p.DeletePixCashInStatic(context.Background(), 45854857)

	require.NoError(t, err)
	assert.Equal(t, int64(45854857), resp.TransactionID)
	assert.Equal(t, "success", resp.Message)
}

func TestPixStatic_Erros(t *testing.T) {
	casos := []struct {
		nome   string
		status int
		corpo  string
		quer   error
	}{
		{"404 vira ErrEntryNotFound", http.StatusNotFound, `{"version":"1.0.0","status":"ERROR","error":{"errorCode":"404","message":"transactionId não existente na base"}}`, ErrEntryNotFound},
		{"429 vira ErrTooManyRequests", http.StatusTooManyRequests, `{"message":"Rate limit is exceeded.","statusCode":429}`, ErrTooManyRequests},
		{"500 com corpo vazio vira ErrDefaultPix", http.StatusInternalServerError, `{}`, ErrDefaultPix},
		{"corpo fora do formato vira ErrDefaultPix", http.StatusBadGateway, `<html>bad gateway</html>`, ErrDefaultPix},
	}
	for _, c := range casos {
		t.Run(c.nome, func(t *testing.T) {
			p, closeSrv := newStaticPix(t, func(w http.ResponseWriter, r *http.Request) {
				w.WriteHeader(c.status)
				_, _ = w.Write([]byte(c.corpo))
			})
			defer closeSrv()

			_, err := p.GetPixCashInStatic(context.Background(), 1)
			assert.Equal(t, c.quer, err)
			_, err = p.DeletePixCashInStatic(context.Background(), 1)
			assert.Equal(t, c.quer, err)
			_, err = p.GetPixCashInStaticImage(context.Background(), 1, 0)
			assert.Equal(t, c.quer, err)
		})
	}
}

func TestPixStatic_ErroDeNegocioDaCelcoinNaoViraDefault(t *testing.T) {
	p, closeSrv := newStaticPix(t, func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusBadRequest)
		_, _ = w.Write([]byte(`{"version":"1.0.0","status":"ERROR","error":{"errorCode":"VLP055","message":"Valor de transactionId deve ser positivo e maior que zero!."}}`))
	})
	defer closeSrv()

	_, err := p.DeletePixCashInStatic(context.Background(), 0)
	require.Error(t, err)
	assert.NotEqual(t, ErrDefaultPix, err)
}

func TestPixCashInStatic_RateLimit(t *testing.T) {
	p, closeSrv := newStaticPix(t, func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusTooManyRequests)
		_, _ = w.Write([]byte(`{"message":"Rate limit is exceeded.","statusCode":429}`))
	})
	defer closeSrv()

	_, err := p.PixCashInStatic(context.Background(), PixCashInStaticRequest{Key: "k", Merchant: staticMerchant()})
	assert.Equal(t, ErrTooManyRequests, err)
}
