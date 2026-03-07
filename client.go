package bessai

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"math"
	"net/http"
	"net/url"
	"strconv"
	"strings"
	"time"
)

var retryableStatusCodes = map[int]bool{
	429: true, 500: true, 502: true, 503: true, 504: true,
}

// HTTPClient wraps net/http with auth, retries, and error mapping.
type HTTPClient struct {
	config     *ClientConfig
	httpClient *http.Client
	userAgent  string
}

func newHTTPClient(cfg *ClientConfig) *HTTPClient {
	return &HTTPClient{
		config: cfg,
		httpClient: &http.Client{
			Timeout: time.Duration(cfg.Timeout) * time.Second,
		},
		userAgent: fmt.Sprintf("bessai-go/%s", Version),
	}
}

// RequestOptions contains optional parameters for HTTP requests.
type RequestOptions struct {
	JSON   interface{}
	Params map[string]string
}

func (c *HTTPClient) buildURL(path string, params map[string]string) string {
	u := c.config.BaseURL + path
	if len(params) == 0 {
		return u
	}
	q := url.Values{}
	for k, v := range params {
		if v != "" {
			q.Set(k, v)
		}
	}
	if encoded := q.Encode(); encoded != "" {
		return u + "?" + encoded
	}
	return u
}

func (c *HTTPClient) setHeaders(req *http.Request) {
	req.Header.Set("Authorization", "Bearer "+c.config.APIKey)
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("Accept", "application/json")
	req.Header.Set("User-Agent", c.userAgent)
	for k, v := range c.config.Headers {
		req.Header.Set(k, v)
	}
}

func backoffDelay(attempt int, retryAfter float64) time.Duration {
	if retryAfter > 0 {
		d := time.Duration(retryAfter * float64(time.Second))
		if d > 60*time.Second {
			d = 60 * time.Second
		}
		return d
	}
	ms := 500.0 * math.Pow(2, float64(attempt))
	if ms > 30000 {
		ms = 30000
	}
	return time.Duration(ms) * time.Millisecond
}

func parseRetryAfter(resp *http.Response) float64 {
	val := resp.Header.Get("Retry-After")
	if val == "" {
		return 0
	}
	if n, err := strconv.ParseFloat(val, 64); err == nil {
		return n
	}
	return 0
}

// Request executes an HTTP request with retry logic.
func (c *HTTPClient) Request(ctx context.Context, method, path string, opts *RequestOptions) (json.RawMessage, error) {
	if opts == nil {
		opts = &RequestOptions{}
	}

	reqURL := c.buildURL(path, opts.Params)

	var bodyReader io.Reader
	if opts.JSON != nil {
		data, err := json.Marshal(opts.JSON)
		if err != nil {
			return nil, fmt.Errorf("failed to marshal request body: %w", err)
		}
		bodyReader = bytes.NewReader(data)
	}

	var lastErr error

	for attempt := 0; attempt <= c.config.MaxRetries; attempt++ {
		var body io.Reader
		if bodyReader != nil {
			if seeker, ok := bodyReader.(io.Seeker); ok {
				if _, err := seeker.Seek(0, io.SeekStart); err != nil {
					return nil, err
				}
			}
			body = bodyReader
		}

		req, err := http.NewRequestWithContext(ctx, method, reqURL, body)
		if err != nil {
			return nil, fmt.Errorf("failed to create request: %w", err)
		}
		c.setHeaders(req)

		resp, err := c.httpClient.Do(req)
		if err != nil {
			if ctx.Err() != nil {
				return nil, &TimeoutError{BessAIError: BessAIError{Message: "request timed out"}}
			}
			lastErr = &ConnectionError{BessAIError: BessAIError{Message: err.Error()}}
			if attempt < c.config.MaxRetries {
				time.Sleep(backoffDelay(attempt, 0))
				continue
			}
			return nil, lastErr
		}

		defer resp.Body.Close()
		respBody, err := io.ReadAll(resp.Body)
		if err != nil {
			lastErr = &BessAIError{Message: fmt.Sprintf("failed to read response: %s", err)}
			if attempt < c.config.MaxRetries {
				time.Sleep(backoffDelay(attempt, 0))
				continue
			}
			return nil, lastErr
		}

		if retryableStatusCodes[resp.StatusCode] && attempt < c.config.MaxRetries {
			ra := parseRetryAfter(resp)
			time.Sleep(backoffDelay(attempt, ra))
			continue
		}

		if resp.StatusCode == 204 {
			return json.RawMessage(`{}`), nil
		}

		var bodyMap map[string]interface{}
		if len(respBody) > 0 {
			_ = json.Unmarshal(respBody, &bodyMap)
		}
		if bodyMap == nil {
			bodyMap = make(map[string]interface{})
		}

		if err := raiseForStatus(resp.StatusCode, bodyMap); err != nil {
			return nil, err
		}

		return json.RawMessage(respBody), nil
	}

	if lastErr != nil {
		return nil, lastErr
	}
	return nil, &BessAIError{Message: "request failed after retries"}
}

// Get performs a GET request.
func (c *HTTPClient) Get(ctx context.Context, path string, params map[string]string) (json.RawMessage, error) {
	return c.Request(ctx, http.MethodGet, path, &RequestOptions{Params: params})
}

// Post performs a POST request.
func (c *HTTPClient) Post(ctx context.Context, path string, body interface{}) (json.RawMessage, error) {
	return c.Request(ctx, http.MethodPost, path, &RequestOptions{JSON: body})
}

// Patch performs a PATCH request.
func (c *HTTPClient) Patch(ctx context.Context, path string, body interface{}) (json.RawMessage, error) {
	return c.Request(ctx, http.MethodPatch, path, &RequestOptions{JSON: body})
}

// Put performs a PUT request.
func (c *HTTPClient) Put(ctx context.Context, path string, body interface{}) (json.RawMessage, error) {
	return c.Request(ctx, http.MethodPut, path, &RequestOptions{JSON: body})
}

// Delete performs a DELETE request.
func (c *HTTPClient) Delete(ctx context.Context, path string) (json.RawMessage, error) {
	return c.Request(ctx, http.MethodDelete, path, nil)
}

// PostWithParams performs a POST request with query params.
func (c *HTTPClient) PostWithParams(ctx context.Context, path string, body interface{}, params map[string]string) (json.RawMessage, error) {
	return c.Request(ctx, http.MethodPost, path, &RequestOptions{JSON: body, Params: params})
}

// GetBytes performs a GET request and returns raw bytes (for file downloads).
func (c *HTTPClient) GetBytes(ctx context.Context, path string, params map[string]string) ([]byte, error) {
	reqURL := c.buildURL(path, params)
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, reqURL, nil)
	if err != nil {
		return nil, fmt.Errorf("failed to create request: %w", err)
	}
	c.setHeaders(req)
	req.Header.Del("Accept")
	req.Header.Del("Content-Type")

	resp, err := c.httpClient.Do(req)
	if err != nil {
		if ctx.Err() != nil {
			return nil, &TimeoutError{BessAIError: BessAIError{Message: "request timed out"}}
		}
		return nil, &ConnectionError{BessAIError: BessAIError{Message: err.Error()}}
	}
	defer resp.Body.Close()

	body, err := io.ReadAll(resp.Body)
	if err != nil {
		return nil, &BessAIError{Message: fmt.Sprintf("failed to read response: %s", err)}
	}

	if resp.StatusCode >= 400 {
		var bodyMap map[string]interface{}
		_ = json.Unmarshal(body, &bodyMap)
		if bodyMap == nil {
			bodyMap = make(map[string]interface{})
		}
		if err := raiseForStatus(resp.StatusCode, bodyMap); err != nil {
			return nil, err
		}
	}

	return body, nil
}

// intToStr converts int to string, returns "" for zero.
func intToStr(n int) string {
	if n == 0 {
		return ""
	}
	return strconv.Itoa(n)
}

// stripEmpty removes entries with empty string values from a map.
func stripEmpty(m map[string]string) map[string]string {
	out := make(map[string]string)
	for k, v := range m {
		if strings.TrimSpace(v) != "" {
			out[k] = v
		}
	}
	return out
}
