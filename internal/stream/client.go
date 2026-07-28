package stream

import (
	"context"
	"bytes"
	"crypto/hmac"
	"crypto/sha256"
"encoding/hex"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"strconv"
	"strings"
	"time"

	"github.com/syumai/workers/cloudflare/fetch"

	"citizen_archive/internal/config"
)

type Client struct {
	accountID         string
	apiToken          string
	webhookSecret     string
	customerSubdomain string
}

func NewClient(cfg config.Config) *Client {
	return &Client{
		accountID:         cfg.StreamAccountID,
		apiToken:          cfg.StreamAPIToken,
		webhookSecret:     cfg.StreamWebhookSecret,
		customerSubdomain: cfg.StreamCustomerSubdomain,
	}
}

type DirectUploadResponse struct {
	UploadURL string `json:"uploadURL"`
	UID       string `json:"uid"`
}

func (c *Client) RequestDirectUpload(maxDurationSeconds int) (*DirectUploadResponse, error) {
	if c.accountID == "" || c.apiToken == "" {
		return nil, fmt.Errorf("stream API is not configured")
	}
	if maxDurationSeconds <= 0 {
		maxDurationSeconds = 3600
	}
	body := map[string]any{
		"maxDurationSeconds": maxDurationSeconds,
	}
	payload, err := json.Marshal(body)
	if err != nil {
		return nil, err
	}
	url := fmt.Sprintf("https://api.cloudflare.com/client/v4/accounts/%s/stream/direct_upload", c.accountID)
	cli := fetch.NewClient()
	req, err := fetch.NewRequest(context.Background(), http.MethodPost, url, bytes.NewReader(payload))
	if err != nil {
		return nil, err
	}
	req.Header.Set("Authorization", "Bearer "+c.apiToken)
	req.Header.Set("Content-Type", "application/json")

	res, err := cli.Do(req, nil)
	if err != nil {
		return nil, err
	}
	defer res.Body.Close()
	raw, err := io.ReadAll(res.Body)
	if err != nil {
		return nil, err
	}
	if res.StatusCode >= 300 {
		return nil, fmt.Errorf("stream API error: %s", string(raw))
	}
	var parsed struct {
		Success bool `json:"success"`
		Result  struct {
			UploadURL string `json:"uploadURL"`
			UID       string `json:"uid"`
		} `json:"result"`
	}
	if err := json.Unmarshal(raw, &parsed); err != nil {
		return nil, err
	}
	if !parsed.Success {
		return nil, fmt.Errorf("stream direct upload failed")
	}
	return &DirectUploadResponse{
		UploadURL: parsed.Result.UploadURL,
		UID:       parsed.Result.UID,
	}, nil
}

func (c *Client) ThumbnailGIFURL(uid string) string {
	sub := c.customerSubdomain
	if sub == "" {
		sub = "customer-subdomain"
	}
	return fmt.Sprintf("https://%s.cloudflarestream.com/%s/thumbnails/thumbnail.gif", sub, uid)
}

func (c *Client) ThumbnailPosterURL(uid string) string {
	sub := c.customerSubdomain
	if sub == "" {
		sub = "customer-subdomain"
	}
	return fmt.Sprintf("https://%s.cloudflarestream.com/%s/thumbnails/thumbnail.jpg", sub, uid)
}

func (c *Client) PlayerIframeURL(uid string) string {
	return fmt.Sprintf("https://iframe.videodelivery.net/%s", uid)
}

type WebhookPayload struct {
	UID    string `json:"uid"`
	Status struct {
		State string `json:"state"`
	} `json:"status"`
}

func (c *Client) ParseWebhook(body []byte) (*WebhookPayload, error) {
	var payload WebhookPayload
	if err := json.Unmarshal(body, &payload); err != nil {
		return nil, err
	}
	return &payload, nil
}

func (c *Client) VerifyWebhookSignature(header string, body []byte) bool {
	if c.webhookSecret == "" {
		return false
	}
	parts := map[string]string{}
	for _, segment := range strings.Split(header, ",") {
		segment = strings.TrimSpace(segment)
		if idx := strings.Index(segment, "="); idx > 0 {
			parts[segment[:idx]] = segment[idx+1:]
		}
	}
	timeStr, sig := parts["time"], parts["sig1"]
	if timeStr == "" || sig == "" {
		return false
	}
	ts, err := strconv.ParseInt(timeStr, 10, 64)
	if err != nil {
		return false
	}
	if time.Now().Unix()-ts > 300 {
		return false
	}
	mac := hmac.New(sha256.New, []byte(c.webhookSecret))
	mac.Write([]byte(timeStr + "."))
	mac.Write(body)
	expected := hex.EncodeToString(mac.Sum(nil))
	return hmac.Equal([]byte(expected), []byte(sig))
}

func MapWebhookStatus(state string) string {
	switch strings.ToLower(state) {
	case "ready":
		return "ready"
	case "error", "failed":
		return "error"
	default:
		return "pending"
	}
}
