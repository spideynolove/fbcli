package meta

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"net/url"
	"time"

	"resty.dev/v3"
)

const (
	defaultBaseURL    = "https://graph.facebook.com/v21.0"
	defaultRetryCount = 3
	defaultTimeout    = 30 * time.Second
	rateLimitThreshold = 80.0
)

type ClientOption func(*Client)

type Client struct {
	resty   *resty.Client
	token   string
	baseURL string
	verbose bool
}

func WithBaseURL(u string) ClientOption {
	return func(c *Client) {
		c.baseURL = u
		c.resty.SetBaseURL(u)
	}
}

func WithVerbose(verbose bool) ClientOption {
	return func(c *Client) {
		c.verbose = verbose
		c.resty.SetDebug(verbose)
	}
}

func WithRetryCount(count int) ClientOption {
	return func(c *Client) {
		c.resty.SetRetryCount(count)
	}
}

func WithHTTPClient(httpClient *http.Client) ClientOption {
	return func(c *Client) {
		c.resty = resty.NewWithClient(httpClient)
		c.resty.SetBaseURL(c.baseURL)
		c.resty.SetAuthToken(c.token)
	}
}

func NewClient(token string, opts ...ClientOption) *Client {
	r := resty.New().
		SetBaseURL(defaultBaseURL).
		SetAuthToken(token).
		SetTimeout(defaultTimeout).
		SetRetryCount(defaultRetryCount).
		SetRetryWaitTime(1 * time.Second).
		SetRetryMaxWaitTime(10 * time.Second)

	c := &Client{
		resty:   r,
		token:   token,
		baseURL: defaultBaseURL,
	}

	r.AddRetryConditions(resty.RetryConditionFunc(func(resp *resty.Response, err error) bool {
		if err != nil {
			return true
		}
		if resp.StatusCode() >= 500 || resp.StatusCode() == 429 {
			return true
		}
		if resp.StatusCode() >= 400 {
			cliErr := NormalizeError(resp.Bytes(), resp.StatusCode())
			if cliErr != nil && cliErr.Retryable {
				return true
			}
		}
		return false
	}))

	r.AddResponseMiddleware(func(client *resty.Client, resp *resty.Response) error {
		hdr := resp.Header()
		appUsage := hdr.Get("X-App-Usage")
		pageUsage := hdr.Get("X-Page-Usage")

		for _, h := range []string{appUsage, pageUsage} {
			if pct := ParseRateUsageHeader(h); pct > rateLimitThreshold {
				time.Sleep(100 * time.Millisecond)
				break
			}
		}
		return nil
	})

	for _, opt := range opts {
		opt(c)
	}

	return c
}

func (c *Client) Get(ctx context.Context, path string, params url.Values, result interface{}) error {
	req := c.resty.R().SetContext(ctx)
	if params != nil {
		req = req.SetQueryParamsFromValues(params)
	}

	resp, err := req.Get(path)
	if err != nil {
		return fmt.Errorf("request failed: %w", err)
	}

	if resp.StatusCode() >= 400 {
		cliErr := NormalizeError(resp.Bytes(), resp.StatusCode())
		if cliErr != nil {
			return cliErr
		}
		return fmt.Errorf("HTTP %d: %s", resp.StatusCode(), resp.Status())
	}

	if result != nil {
		if err := json.Unmarshal(resp.Bytes(), result); err != nil {
			return fmt.Errorf("failed to decode response: %w", err)
		}
	}
	return nil
}

func (c *Client) Post(ctx context.Context, path string, body interface{}, result interface{}) error {
	req := c.resty.R().SetContext(ctx)
	if body != nil {
		req = req.SetBody(body)
	}

	resp, err := req.Post(path)
	if err != nil {
		return fmt.Errorf("request failed: %w", err)
	}

	if resp.StatusCode() >= 400 {
		cliErr := NormalizeError(resp.Bytes(), resp.StatusCode())
		if cliErr != nil {
			return cliErr
		}
		return fmt.Errorf("HTTP %d: %s", resp.StatusCode(), resp.Status())
	}

	if result != nil {
		if err := json.Unmarshal(resp.Bytes(), result); err != nil {
			return fmt.Errorf("failed to decode response: %w", err)
		}
	}
	return nil
}

func (c *Client) Delete(ctx context.Context, path string, result interface{}) error {
	req := c.resty.R().SetContext(ctx)

	resp, err := req.Delete(path)
	if err != nil {
		return fmt.Errorf("request failed: %w", err)
	}

	if resp.StatusCode() >= 400 {
		cliErr := NormalizeError(resp.Bytes(), resp.StatusCode())
		if cliErr != nil {
			return cliErr
		}
		return fmt.Errorf("HTTP %d: %s", resp.StatusCode(), resp.Status())
	}

	if result != nil {
		if err := json.Unmarshal(resp.Bytes(), result); err != nil {
			return fmt.Errorf("failed to decode response: %w", err)
		}
	}
	return nil
}
