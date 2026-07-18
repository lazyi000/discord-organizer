package api

import (
	"bytes"
	"encoding/json"
	"fmt"
	"io"
	"math"
	"net/http"
	"strconv"
	"time"

	"discord-organizer/internal/model"
)

const (
	BaseURL     = "https://discord.com/api/v9"
	ContentType = "application/json"
	UserAgent   = "Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36"
)

type Client struct {
	Token      string
	HTTPClient *http.Client
}

func NewClient(token string) *Client {
	return &Client{
		Token: token,
		HTTPClient: &http.Client{
			Timeout: 15 * time.Second,
		},
	}
}

type rateLimitBody struct {
	Message    string  `json:"message"`
	RetryAfter float64 `json:"retry_after"`
	Global     bool    `json:"global"`
}

func (c *Client) doRequest(method, path string, body interface{}, target interface{}) error {
	maxRetries := 3

	for attempt := 0; attempt <= maxRetries; attempt++ {
		err := c.doRequestOnce(method, path, body, target)
		if err == nil {
			return nil
		}

		rlErr, ok := err.(*rateLimitError)
		if !ok || attempt >= maxRetries {
			return err
		}

		waitTime := time.Duration(math.Ceil(rlErr.RetryAfter*1000)) * time.Millisecond
		if waitTime < 50*time.Millisecond {
			waitTime = 500 * time.Millisecond
		}
		if waitTime > 10*time.Second {
			waitTime = 10 * time.Second
		}

		time.Sleep(waitTime)
	}

	return fmt.Errorf("max retries exceeded")
}

type rateLimitError struct {
	RetryAfter float64
	Global     bool
}

func (e *rateLimitError) Error() string {
	return fmt.Sprintf("rate limited: retry_after=%.2f, global=%v", e.RetryAfter, e.Global)
}

func (c *Client) doRequestOnce(method, path string, body interface{}, target interface{}) error {
	url := BaseURL + path

	var reqBody io.Reader
	if body != nil {
		data, err := json.Marshal(body)
		if err != nil {
			return fmt.Errorf("marshal request body: %w", err)
		}
		reqBody = bytes.NewReader(data)
	}

	req, err := http.NewRequest(method, url, reqBody)
	if err != nil {
		return fmt.Errorf("create request: %w", err)
	}

	req.Header.Set("Authorization", c.Token)
	if body != nil {
		req.Header.Set("Content-Type", ContentType)
	}
	req.Header.Set("User-Agent", UserAgent)

	if method == http.MethodPatch {
		req.Header.Set("X-Discord-Timezone", "UTC")
	}

	resp, err := c.HTTPClient.Do(req)
	if err != nil {
		return fmt.Errorf("execute request: %w", err)
	}
	defer resp.Body.Close()

	data, err := io.ReadAll(resp.Body)
	if err != nil {
		return fmt.Errorf("read response: %w", err)
	}

	if resp.StatusCode == http.StatusTooManyRequests {
		var rlBody rateLimitBody
		if json.Unmarshal(data, &rlBody) == nil && rlBody.RetryAfter > 0 {
			return &rateLimitError{
				RetryAfter: rlBody.RetryAfter,
				Global:     rlBody.Global,
			}
		}
		if retryAfter := resp.Header.Get("X-RateLimit-Reset-After"); retryAfter != "" {
			if sec, err := strconv.ParseFloat(retryAfter, 64); err == nil && sec > 0 {
				return &rateLimitError{RetryAfter: sec}
			}
		}
		if retryAfter := resp.Header.Get("Retry-After"); retryAfter != "" {
			if sec, err := strconv.ParseFloat(retryAfter, 64); err == nil && sec > 0 {
				return &rateLimitError{RetryAfter: sec}
			}
		}
		return &rateLimitError{RetryAfter: 1.0}
	}

	if resp.StatusCode == http.StatusUnauthorized {
		return fmt.Errorf("invalid token (unauthorized)")
	}

	if resp.StatusCode < 200 || resp.StatusCode >= 300 {
		var errResp model.ErrorResponse
		json.Unmarshal(data, &errResp)
		if errResp.Message != "" {
			return fmt.Errorf("discord api error (%d): %s", resp.StatusCode, errResp.Message)
		}
		return fmt.Errorf("discord api error (%d): %s", resp.StatusCode, string(data))
	}

	if target != nil {
		if err := json.Unmarshal(data, target); err != nil {
			return fmt.Errorf("unmarshal response: %w", err)
		}
	}

	return nil
}

func (c *Client) GetMe() (*model.User, error) {
	var user model.User
	if err := c.doRequest(http.MethodGet, "/users/@me", nil, &user); err != nil {
		return nil, err
	}
	return &user, nil
}
