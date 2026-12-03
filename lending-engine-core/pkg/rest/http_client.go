package rest

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"time"

	"github.com/crediq/core/pkg/contextdecorator"
)

type HTTPClient interface {
	DoRequest(ctx context.Context, method, url string, headers map[string]string, body interface{}) ([]byte, int, error)
}

type httpClient struct {
	client    *http.Client
	decorator *contextdecorator.ContextDecorator
}

func NewHTTPClient() HTTPClient {
	return &httpClient{
		client: &http.Client{
			Timeout: 30 * time.Second, // Default safe timeout
		},
		decorator: contextdecorator.NewContextDecorator(),
	}
}

func (c *httpClient) DoRequest(ctx context.Context, method, url string, headers map[string]string, body interface{}) ([]byte, int, error) {
	var bodyReader io.Reader
	if body != nil {
		jsonBody, err := json.Marshal(body)
		if err != nil {
			return nil, 0, fmt.Errorf("failed to marshal request body: %w", err)
		}
		bodyReader = bytes.NewBuffer(jsonBody)
	}

	req, err := http.NewRequestWithContext(ctx, method, url, bodyReader)
	if err != nil {
		return nil, 0, fmt.Errorf("failed to create request: %w", err)
	}

	// Propagate Context Headers
	if reqID := c.decorator.GetRequestIDCtx(ctx); reqID != "" {
		req.Header.Set(contextdecorator.RequestIDHeaderKey, reqID)
	}
	if corrID := c.decorator.GetCorrelationIDCtx(ctx); corrID != "" {
		req.Header.Set(contextdecorator.CorrelationIDHeaderKey, corrID)
	}

	// Set Default Headers
	req.Header.Set("Content-Type", "application/json")
	for k, v := range headers {
		req.Header.Set(k, v)
	}

	resp, err := c.client.Do(req)
	if err != nil {
		return nil, 0, fmt.Errorf("request failed: %w", err)
	}
	defer resp.Body.Close()

	respBody, err := io.ReadAll(resp.Body)
	if err != nil {
		return nil, resp.StatusCode, fmt.Errorf("failed to read response body: %w", err)
	}

	return respBody, resp.StatusCode, nil
}
