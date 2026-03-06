package checker

import (
	"context"
	"encoding/json"
	"fmt"
	"io"
	"log/slog"
	"net/http"
	"net/url"
	"time"
)

const timeout = time.Duration(10) * time.Second

type IChecker interface {
	GetLatestVersion(ctx context.Context, modulePath string) (string, error)
}

type versionInfo struct {
	//nolint:tagliatelle // contract
	Version string `json:"Version"`
	//nolint:tagliatelle // contract
	Time string `json:"Time"`
}

type Checker struct {
	client  *http.Client
	baseURL string
	logger  *slog.Logger
}

//nolint:iface // mocking
func NewChecker(logger *slog.Logger) IChecker {
	return &Checker{
		client: &http.Client{
			Timeout: timeout,
		},
		baseURL: "https://proxy.golang.org",
		logger:  logger,
	}
}

func (c *Checker) WithHTTPClient(client *http.Client) *Checker {
	c.client = client
	return c
}

func (c *Checker) GetLatestVersion(ctx context.Context, modulePath string) (string, error) {
	encodedPath := url.PathEscape(modulePath)
	reqURL := fmt.Sprintf("%s/%s/@latest", c.baseURL, encodedPath)

	c.logger.DebugContext(ctx, "fetching version", "module", modulePath, "url", reqURL)

	req, err := http.NewRequestWithContext(ctx, http.MethodGet, reqURL, http.NoBody)
	if err != nil {
		return "", fmt.Errorf("%w: %s: %w", ErrCreateRequest, modulePath, err)
	}

	req.Header.Set("User-Agent", "go-mod-updater/1.0")

	resp, err := c.client.Do(req)
	if err != nil {
		c.logger.DebugContext(ctx, "request failed", "module", modulePath, "error", err)
		return "", fmt.Errorf("%w: %s: %w", ErrRequestProxy, modulePath, err)
	}
	defer func() { _ = resp.Body.Close() }()

	switch resp.StatusCode {
	case http.StatusOK:
	case http.StatusNotFound:
		c.logger.DebugContext(ctx, "module not found", "module", modulePath)
		return "", fmt.Errorf("%w: %s", ErrModuleNotFound, modulePath)
	case http.StatusForbidden:
		c.logger.WarnContext(ctx, "access denied", "module", modulePath)
		return "", fmt.Errorf("%w: %s", ErrAccessDenied, modulePath)
	case http.StatusTooManyRequests:
		c.logger.WarnContext(ctx, "rate limited", "module", modulePath)
		return "", fmt.Errorf("%w: %s", ErrRateLimited, modulePath)
	default:
		c.logger.DebugContext(ctx, "unexpected status", "module", modulePath, "status", resp.StatusCode)
		return "", fmt.Errorf("%w: %s: %d", ErrUnexpectedStatus, modulePath, resp.StatusCode)
	}

	body, err := io.ReadAll(resp.Body)
	if err != nil {
		return "", fmt.Errorf("%w: %s: %w", ErrReadResponse, modulePath, err)
	}

	var info versionInfo
	if err := json.Unmarshal(body, &info); err != nil {
		return "", fmt.Errorf("%w: %s: %w", ErrParseJSON, modulePath, err)
	}

	if info.Version == "" {
		return "", fmt.Errorf("%w: %s", ErrEmptyVersion, modulePath)
	}

	c.logger.DebugContext(ctx, "version fetched", "module", modulePath, "version", info.Version)
	return info.Version, nil
}
