package e2e

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/renatofagalde/module-service-client/internal/transport"
	"github.com/renatofagalde/module-service-client/pkg/domain"
)

func TestHTTPCaller_ForwardsHeadersAndReturnsResponse(t *testing.T) {
	var gotAuth, gotCorr, gotCompany, gotUser string
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		gotAuth = r.Header.Get("Authorization")
		gotCorr = r.Header.Get("X-Correlation-ID")
		gotCompany = r.Header.Get("X-Company-ID")
		gotUser = r.Header.Get("X-User-ID")
		w.WriteHeader(http.StatusOK)
		_ = json.NewEncoder(w).Encode(map[string]any{"found": []string{"a"}, "not_found": []string{}})
	}))
	defer server.Close()

	caller := transport.NewHTTPCaller(nil)

	resp, err := caller.Do(context.Background(),
		domain.Endpoint{Service: "app-pes", BaseURL: server.URL},
		domain.Request{Method: http.MethodPost, Path: "/pes/persons/batch", Body: []byte(`{"ids":["a"]}`)},
		domain.Meta{Authorization: "Bearer tok", CorrelationID: "cid-1", CompanyID: "comp-1", UserID: "user-1"},
	)

	require.NoError(t, err)
	assert.Equal(t, http.StatusOK, resp.StatusCode)
	assert.Equal(t, "Bearer tok", gotAuth)
	assert.Equal(t, "cid-1", gotCorr)
	assert.Equal(t, "comp-1", gotCompany)
	assert.Equal(t, "user-1", gotUser)

	var decoded struct {
		Found    []string `json:"found"`
		NotFound []string `json:"not_found"`
	}
	require.NoError(t, resp.DecodeJSON(&decoded))
	assert.Equal(t, []string{"a"}, decoded.Found)
}

func TestHTTPCaller_TimeoutIsServiceUnavailable(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		time.Sleep(200 * time.Millisecond)
		w.WriteHeader(http.StatusOK)
	}))
	defer server.Close()

	caller := transport.NewHTTPCaller(&http.Client{Timeout: 30 * time.Millisecond})

	_, err := caller.Do(context.Background(),
		domain.Endpoint{Service: "app-pes", BaseURL: server.URL},
		domain.Request{Method: http.MethodGet, Path: "/slow"},
		domain.Meta{},
	)

	assert.ErrorIs(t, err, domain.ErrServiceUnavailable)
}
