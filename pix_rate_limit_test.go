package celcoin

import (
	"context"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/stretchr/testify/assert"
)

// A Celcoin responde 429 com {"message":...,"statusCode":429}, que não é o formato de erro do Pix:
// o SDK deve devolver ErrTooManyRequests e não o ErrDefaultPix genérico (500).
func TestPixGet_RateLimitDevolveErrTooManyRequests(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusTooManyRequests)
		_, _ = w.Write([]byte(`{"message":"Rate limit is exceeded. Try again in 55 seconds.","statusCode":429}`))
	}))
	defer srv.Close()

	p := NewPix(srv.Client(), Session{APIEndpoint: srv.URL})
	id := "2750102967"

	_, err := p.GetPixCashInDueDate(context.Background(), &id)
	assert.Equal(t, ErrTooManyRequests, err)

	_, err = p.GetPixCashInImmediate(context.Background(), &id)
	assert.Equal(t, ErrTooManyRequests, err)
}
