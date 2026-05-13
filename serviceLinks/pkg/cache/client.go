package cache

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"github.com/rs/zerolog"
	"net/http"
	"time"
)

type Client struct {
	baseURL string
	http    *http.Client
	log     zerolog.Logger
}

func NewClient(baseURL string, log zerolog.Logger) *Client {
	log.Info().Msg("Cache is connected")
	return &Client{
		baseURL: baseURL,
		http: &http.Client{
			Timeout: 2 * time.Second,
		},
		log: log,
	}
}

func (c *Client) Set(ctx context.Context, key, value string, ttl int) error {
	reqBody := map[string]interface{}{
		"key":   key,
		"value": value,
		"ttl":   ttl,
	}
	data, _ := json.Marshal(reqBody)

	req, err := http.NewRequestWithContext(ctx, "POST", c.baseURL+"/cache", bytes.NewReader(data))
	if err != nil {
		c.log.Warn().Err(err).Msg("setter request failed")
		return err
	}
	req.Header.Set("Content-Type", "application/json")

	resp, err := c.http.Do(req)
	if err != nil {
		c.log.Warn().Err(err).Msg("dont get response from setter http")
		return err
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusCreated {
		c.log.Warn().Err(err).Int("StatusCode", resp.StatusCode).Msg("cache error")
		return fmt.Errorf("cache error: %d", resp.StatusCode)
	}
	c.log.Info().Msg("cache setter succeed")
	return nil
}

func (c *Client) Get(ctx context.Context, key string) (string, error) {
	req, err := http.NewRequestWithContext(ctx, "GET", c.baseURL+"/cache/"+key, nil)
	if err != nil {
		c.log.Warn().Err(err).Msg("getter request failed")
		return "", err
	}

	resp, err := c.http.Do(req)
	if err != nil {
		c.log.Warn().Err(err).Msg("dont get response from getter http")
		return "", err
	}
	defer resp.Body.Close()

	if resp.StatusCode == http.StatusNotFound {
		c.log.Warn().Err(err).Int("StatusCode", resp.StatusCode).
			Msg("getter status not found")
		return "", nil
	}
	if resp.StatusCode != http.StatusOK {
		c.log.Warn().Err(err).Int("StatusCode", resp.StatusCode).
			Msg("getter status not OK")
		return "", fmt.Errorf("cache error: %d", resp.StatusCode)
	}

	var result struct {
		Value string `json:"value"`
	}
	if err := json.NewDecoder(resp.Body).Decode(&result); err != nil {
		c.log.Warn().Err(err).Msg("getter json decoder error")
		return "", err
	}

	c.log.Info().Msg("cache getter succeed")
	return result.Value, nil
}
