package fetch

import (
	"bytes"
	"context"
	"fmt"
	"net/http"
	"time"

	"feastogether/config"
)

const defaultTimeout = 15 * time.Second

// Client wraps an http.Client to send requests to the Feastogether API.
type Client struct {
	httpClient *http.Client
}

// NewClient creates a Client. If httpClient is nil, a default client with a
// sensible timeout is used.
func NewClient(httpClient *http.Client) *Client {
	if httpClient == nil {
		httpClient = &http.Client{Timeout: defaultTimeout}
	}
	return &Client{httpClient: httpClient}
}

// Post sends a JSON POST request with the required browser and auth headers.
func (c *Client) Post(ctx context.Context, endpoint string, body []byte, user config.User, token string) (*http.Response, error) {
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, endpoint, bytes.NewReader(body))
	if err != nil {
		return nil, fmt.Errorf("create http request: %w", err)
	}

	applyHeaders(req, user, token)

	resp, err := c.httpClient.Do(req)
	if err != nil {
		return nil, fmt.Errorf("execute http request: %w", err)
	}

	return resp, nil
}

func applyHeaders(req *http.Request, user config.User, token string) {
	if token != "" {
		req.Header.Set("Authorization", "Bearer "+token)
	}

	req.Header.Set("act", user.Account)
	req.Header.Set("Cookie", fmt.Sprintf("_ga=%s; _ga_9PQXQP3QD6=%s", user.GA, user.GA9PQXQP3QD6))

	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("Accept", "application/json")
	req.Header.Set("authority", "www.feastogether.com.tw")
	req.Header.Set("accept-language", "zh-TW,zh;q=0.9,en-US;q=0.8,en;q=0.7")
	req.Header.Set("cache-control", "no-cache")
	req.Header.Set("origin", "https://www.feastogether.com.tw")
	req.Header.Set("pragma", "no-cache")
	req.Header.Set("referer", "https://www.feastogether.com.tw/booking/Inparadise/search")
	req.Header.Set("sec-ch-ua", `"Google Chrome";v="111", "Not(A:Brand";v="8", "Chromium";v="111"`)
	req.Header.Set("sec-ch-ua-mobile", "?0")
	req.Header.Set("sec-ch-ua-platform", `"macOS"`)
	req.Header.Set("sec-fetch-dest", "empty")
	req.Header.Set("sec-fetch-mode", "cors")
	req.Header.Set("sec-fetch-site", "same-origin")
	req.Header.Set("user-agent", "Mozilla/5.0 (Macintosh; Intel Mac OS X 10_15_7) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/111.0.0.0 Safari/537.36")
}
