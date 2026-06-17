package transport

import (
	"bytes"
	"context"
	"fmt"
	"io"
	"log/slog"
	"net/http"
	"strings"
	"time"

	"github.com/renatofagalde/module-service-client/pkg/domain"
)

type httpCaller struct {
	client *http.Client
}

// NewHTTPCaller implementa domain.Caller. client nil = default com timeout
// curto (fail-closed pra chamada sincrona).
func NewHTTPCaller(client *http.Client) domain.Caller {
	if client == nil {
		client = &http.Client{Timeout: 5 * time.Second}
	}
	return &httpCaller{client: client}
}

func (h *httpCaller) Do(ctx context.Context, endpoint domain.Endpoint, req domain.Request, meta domain.Meta) (*domain.Response, error) {
	url := strings.TrimRight(endpoint.BaseURL, "/") + "/" + strings.TrimLeft(req.Path, "/")

	logger := slog.With(
		slog.String("correlation_id", meta.CorrelationID),
		slog.String("caller", "service-client"),
		slog.String("service", endpoint.Service),
		slog.String("uri", url),
		slog.String("method", req.Method),
	)

	var body io.Reader
	if len(req.Body) > 0 {
		body = bytes.NewReader(req.Body)
	}

	httpReq, err := http.NewRequestWithContext(ctx, req.Method, url, body)
	if err != nil {
		return nil, err
	}
	if len(req.Body) > 0 {
		httpReq.Header.Set("Content-Type", "application/json")
	}
	if meta.Authorization != "" {
		httpReq.Header.Set("Authorization", meta.Authorization)
	}
	if meta.CorrelationID != "" {
		httpReq.Header.Set("X-Correlation-ID", meta.CorrelationID)
	}
	if meta.CompanyID != "" {
		httpReq.Header.Set("X-Company-ID", meta.CompanyID)
	}
	if meta.UserID != "" {
		httpReq.Header.Set("X-User-ID", meta.UserID)
	}

	logger.InfoContext(ctx, "service call started")

	resp, err := h.client.Do(httpReq)
	if err != nil {
		logger.ErrorContext(ctx, "service call failed", slog.String("error", err.Error()))
		return nil, fmt.Errorf("%w: %v", domain.ErrServiceUnavailable, err)
	}
	defer resp.Body.Close()

	respBody, err := io.ReadAll(resp.Body)
	if err != nil {
		logger.ErrorContext(ctx, "read response failed", slog.String("error", err.Error()))
		return nil, fmt.Errorf("%w: %v", domain.ErrServiceUnavailable, err)
	}

	logger.InfoContext(ctx, "service call done", slog.Int("status", resp.StatusCode))

	return &domain.Response{
		StatusCode: resp.StatusCode,
		Body:       respBody,
		Header:     resp.Header,
	}, nil
}
