package exchange

import (
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func newTestService(t *testing.T, handler http.HandlerFunc) (*ExchangeService, *httptest.Server) {
	t.Helper()
	server := httptest.NewServer(handler)
	svc := NewExchangeService(server.URL)
	return svc, server
}

func TestGetRate_Success(t *testing.T) {
	svc, server := newTestService(t, func(w http.ResponseWriter, r *http.Request) {
		assert.Equal(t, "/convert", r.URL.Path)
		assert.Equal(t, "USD", r.URL.Query().Get("from"))
		assert.Equal(t, "EUR", r.URL.Query().Get("to"))

		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusOK)
		_, _ = w.Write([]byte(`{"base":"USD","target":"EUR","rate":0.92}`))
	})
	defer server.Close()

	rate, err := svc.GetRate("USD", "EUR")
	require.NoError(t, err)
	assert.Equal(t, 0.92, rate)
}

func TestGetRate_APIBusinessError(t *testing.T) {
	tests := []struct {
		name       string
		statusCode int
	}{
		{"404 not found", http.StatusNotFound},
		{"400 bad request", http.StatusBadRequest},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			svc, server := newTestService(t, func(w http.ResponseWriter, r *http.Request) {
				w.Header().Set("Content-Type", "application/json")
				w.WriteHeader(tt.statusCode)
				_, _ = w.Write([]byte(`{"error":"invalid currency pair"}`))
			})
			defer server.Close()

			rate, err := svc.GetRate("XXX", "YYY")
			require.Error(t, err)
			assert.Equal(t, 0.0, rate)
			assert.Contains(t, err.Error(), "api error")
			assert.Contains(t, err.Error(), "invalid currency pair")
		})
	}
}

func TestGetRate_MalformedJSON(t *testing.T) {
	svc, server := newTestService(t, func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusOK)
		_, _ = w.Write([]byte("Internal Server Error - not json"))
	})
	defer server.Close()

	rate, err := svc.GetRate("USD", "EUR")
	require.Error(t, err)
	assert.Equal(t, 0.0, rate)
	assert.Contains(t, err.Error(), "decode error")
}

func TestGetRate_SlowResponseTimeout(t *testing.T) {
	svc, server := newTestService(t, func(w http.ResponseWriter, r *http.Request) {
		time.Sleep(300 * time.Millisecond)
		_, _ = w.Write([]byte(`{"rate":1.0}`))
	})
	defer server.Close()

	svc.Client.Timeout = 50 * time.Millisecond

	rate, err := svc.GetRate("USD", "EUR")
	require.Error(t, err)
	assert.Equal(t, 0.0, rate)
	assert.Contains(t, err.Error(), "network error")
}

func TestGetRate_ServerPanic500(t *testing.T) {
	svc, server := newTestService(t, func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusInternalServerError)
		_, _ = w.Write([]byte(`{}`))
	})
	defer server.Close()

	rate, err := svc.GetRate("USD", "EUR")
	require.Error(t, err)
	assert.Equal(t, 0.0, rate)
	assert.Contains(t, err.Error(), "unexpected status: 500")
}

func TestGetRate_EmptyBody(t *testing.T) {
	svc, server := newTestService(t, func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusOK)
	})
	defer server.Close()

	rate, err := svc.GetRate("USD", "EUR")
	require.Error(t, err)
	assert.Equal(t, 0.0, rate)
	assert.True(t,
		strings.Contains(err.Error(), "decode error") || strings.Contains(err.Error(), "EOF"),
		"expected decode error for empty body, got: %v", err)
}
