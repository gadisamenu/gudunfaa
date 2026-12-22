// Package cdn purges cached pages so changes and removals reach every copy.
package cdn

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"log/slog"
	"net/http"
	"time"
)

type Purger interface {
	Purge(ctx context.Context, urls []string) error
}

// LogPurger is used in development, where there is no CDN.
type LogPurger struct{}

func (LogPurger) Purge(ctx context.Context, urls []string) error {
	slog.InfoContext(ctx, "cdn purge (dev, no-op)", "urls", urls)
	return nil
}

type Cloudflare struct {
	ZoneID string
	Token  string
	Client *http.Client
}

func NewCloudflare(zoneID, token string) *Cloudflare {
	return &Cloudflare{ZoneID: zoneID, Token: token, Client: &http.Client{Timeout: 10 * time.Second}}
}

// Cloudflare accepts at most 30 URLs per purge request.
const cloudflareBatch = 30

func (c *Cloudflare) Purge(ctx context.Context, urls []string) error {
	for start := 0; start < len(urls); start += cloudflareBatch {
		end := min(start+cloudflareBatch, len(urls))
		if err := c.purgeBatch(ctx, urls[start:end]); err != nil {
			return err
		}
	}
	return nil
}

func (c *Cloudflare) purgeBatch(ctx context.Context, urls []string) error {
	body, _ := json.Marshal(map[string][]string{"files": urls})
	endpoint := fmt.Sprintf("https://api.cloudflare.com/client/v4/zones/%s/purge_cache", c.ZoneID)
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, endpoint, bytes.NewReader(body))
	if err != nil {
		return err
	}
	req.Header.Set("Authorization", "Bearer "+c.Token)
	req.Header.Set("Content-Type", "application/json")

	resp, err := c.Client.Do(req)
	if err != nil {
		return fmt.Errorf("cloudflare purge: %w", err)
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		return fmt.Errorf("cloudflare purge: status %d", resp.StatusCode)
	}
	return nil
}
