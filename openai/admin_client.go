package openai

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"net/url"
	"os"
	"time"

	"github.com/turbot/steampipe-plugin-sdk/v6/plugin"
)

const openAIAPIBaseURL = "https://api.openai.com/v1"

var adminHTTPClient = &http.Client{Timeout: 30 * time.Second}

type adminClient struct {
	apiKey     string
	baseURL    string
	httpClient *http.Client
}

func connectAdmin(d *plugin.QueryData) (*adminClient, error) {
	apiKey := os.Getenv("OPENAI_ADMIN_KEY")
	if config := GetConfig(d.Connection); config.AdminAPIKey != nil {
		apiKey = *config.AdminAPIKey
	}
	if apiKey == "" {
		return nil, errors.New("configure admin_api_key or OPENAI_ADMIN_KEY to query OpenAI admin tables")
	}
	return &adminClient{
		apiKey:     apiKey,
		baseURL:    openAIAPIBaseURL,
		httpClient: adminHTTPClient,
	}, nil
}

func (c *adminClient) get(ctx context.Context, path string, params url.Values, destination any) error {
	endpoint := c.baseURL + path
	if len(params) > 0 {
		endpoint += "?" + params.Encode()
	}
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, endpoint, nil)
	if err != nil {
		return err
	}
	req.Header.Set("Authorization", "Bearer "+c.apiKey)
	req.Header.Set("Accept", "application/json")

	resp, err := c.httpClient.Do(req)
	if err != nil {
		return err
	}
	defer func() { _ = resp.Body.Close() }()
	if resp.StatusCode != http.StatusOK {
		return fmt.Errorf("OpenAI GET %s: status code: %d", path, resp.StatusCode)
	}
	if err := json.NewDecoder(resp.Body).Decode(destination); err != nil {
		return fmt.Errorf("decode OpenAI GET %s response: %w", path, err)
	}
	return nil
}

func listAdminPages[T any](ctx context.Context, c *adminClient, path string, params url.Values, visit func(T) (bool, error)) error {
	for {
		var page struct {
			Data    []T    `json:"data"`
			HasMore bool   `json:"has_more"`
			LastID  string `json:"last_id"`
		}
		if err := c.get(ctx, path, params, &page); err != nil {
			return err
		}
		for _, item := range page.Data {
			more, err := visit(item)
			if err != nil || !more {
				return err
			}
		}
		if !page.HasMore {
			return nil
		}
		if len(page.Data) == 0 || page.LastID == "" || page.LastID == params.Get("after") {
			return fmt.Errorf("OpenAI GET %s: missing or unchanged pagination cursor", path)
		}
		params.Set("after", page.LastID)
	}
}
