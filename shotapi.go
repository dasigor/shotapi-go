// Package shotapi provides a Go client for the ShotAPI Screenshot & Rendering API.
//
// Usage:
//
//	client := shotapi.NewClient("sk_your_api_key")
//	image, err := client.Screenshot("https://example.com", nil)
//	if err != nil {
//	    log.Fatal(err)
//	}
//	os.WriteFile("screenshot.png", image, 0644)
package shotapi

import (
	"bytes"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"time"
)

const (
	DefaultBaseURL = "https://shotapi.net"
	DefaultTimeout = 60 * time.Second
)

// Client is the ShotAPI client.
type Client struct {
	APIKey     string
	BaseURL    string
	HTTPClient *http.Client
}

// NewClient creates a new ShotAPI client.
func NewClient(apiKey string) *Client {
	return &Client{
		APIKey:  apiKey,
		BaseURL: DefaultBaseURL,
		HTTPClient: &http.Client{
			Timeout: DefaultTimeout,
		},
	}
}

// WithBaseURL sets a custom base URL.
func (c *Client) WithBaseURL(url string) *Client {
	c.BaseURL = url
	return c
}

// WithTimeout sets a custom timeout.
func (c *Client) WithTimeout(timeout time.Duration) *Client {
	c.HTTPClient.Timeout = timeout
	return c
}

// ScreenshotOptions contains options for taking screenshots.
type ScreenshotOptions struct {
	Width             int               `json:"width,omitempty"`
	Height            int               `json:"height,omitempty"`
	FullPage          bool              `json:"full_page,omitempty"`
	Format            string            `json:"format,omitempty"` // png, jpeg, webp, pdf
	Quality           int               `json:"quality,omitempty"`
	Delay             float64           `json:"delay,omitempty"`
	Mockup            string            `json:"mockup,omitempty"` // browser, iphone, macbook, ipad
	Selector          string            `json:"selector,omitempty"`
	DeviceScaleFactor float64           `json:"device_scale_factor,omitempty"`
	DarkMode          bool              `json:"dark_mode,omitempty"`
	CustomCSS         string            `json:"custom_css,omitempty"`
	CustomJS          string            `json:"custom_js,omitempty"`
	Headers           map[string]string `json:"headers,omitempty"`
	UserAgent         string            `json:"user_agent,omitempty"`
	Cookies           []Cookie          `json:"cookies,omitempty"`
	WaitForSelector   string            `json:"wait_for_selector,omitempty"`
	ClickSelector     string            `json:"click_selector,omitempty"`
	HideSelectors     []string          `json:"hide_selectors,omitempty"`
	Geolocation       *Geolocation      `json:"geolocation,omitempty"`
	Timezone          string            `json:"timezone,omitempty"`
	BlockAds          bool              `json:"block_ads,omitempty"`
}

// Cookie represents a browser cookie.
type Cookie struct {
	Name     string `json:"name"`
	Value    string `json:"value"`
	Domain   string `json:"domain,omitempty"`
	Path     string `json:"path,omitempty"`
	Expires  int64  `json:"expires,omitempty"`
	HTTPOnly bool   `json:"httpOnly,omitempty"`
	Secure   bool   `json:"secure,omitempty"`
	SameSite string `json:"sameSite,omitempty"`
}

// Geolocation represents geographic coordinates.
type Geolocation struct {
	Latitude  float64 `json:"latitude"`
	Longitude float64 `json:"longitude"`
	Accuracy  float64 `json:"accuracy,omitempty"`
}

// RenderOptions contains options for rendering HTML.
type RenderOptions struct {
	CSS               string  `json:"css,omitempty"`
	Width             int     `json:"width,omitempty"`
	Height            int     `json:"height,omitempty"`
	Format            string  `json:"format,omitempty"` // png, jpeg
	DeviceScaleFactor float64 `json:"device_scale_factor,omitempty"`
	CustomJS          string  `json:"custom_js,omitempty"`
}

// MetadataOptions contains options for metadata extraction.
type MetadataOptions struct {
	ExtractMarkdown bool `json:"extract_markdown,omitempty"`
}

// MetadataResult contains extracted metadata.
type MetadataResult struct {
	URL          string   `json:"url"`
	Title        string   `json:"title,omitempty"`
	Description  string   `json:"description,omitempty"`
	OGTitle      string   `json:"og_title,omitempty"`
	OGDescription string  `json:"og_description,omitempty"`
	OGImage      string   `json:"og_image,omitempty"`
	OGType       string   `json:"og_type,omitempty"`
	Favicon      string   `json:"favicon,omitempty"`
	Canonical    string   `json:"canonical,omitempty"`
	Technologies []string `json:"technologies,omitempty"`
	Markdown     string   `json:"markdown,omitempty"`
}

// BatchResult contains batch processing results.
type BatchResult struct {
	Results []BatchResultItem `json:"results"`
}

// BatchResultItem contains a single batch result.
type BatchResultItem struct {
	URL      string `json:"url"`
	Filename string `json:"filename,omitempty"`
	Error    string `json:"error,omitempty"`
}

// DiffOptions contains options for visual diff.
type DiffOptions struct {
	Width  int `json:"width,omitempty"`
	Height int `json:"height,omitempty"`
}

// DiffResult contains diff comparison results.
type DiffResult struct {
	Image      []byte
	Percentage float64
}

// APIError represents an API error response.
type APIError struct {
	StatusCode int
	Message    string
}

func (e *APIError) Error() string {
	return fmt.Sprintf("ShotAPI error (%d): %s", e.StatusCode, e.Message)
}

func (c *Client) doRequest(endpoint string, payload interface{}) (*http.Response, error) {
	body, err := json.Marshal(payload)
	if err != nil {
		return nil, err
	}

	req, err := http.NewRequest("POST", c.BaseURL+endpoint, bytes.NewReader(body))
	if err != nil {
		return nil, err
	}

	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("X-API-Key", c.APIKey)

	resp, err := c.HTTPClient.Do(req)
	if err != nil {
		return nil, err
	}

	if resp.StatusCode >= 400 {
		defer resp.Body.Close()
		bodyBytes, _ := io.ReadAll(resp.Body)
		return nil, &APIError{
			StatusCode: resp.StatusCode,
			Message:    string(bodyBytes),
		}
	}

	return resp, nil
}

// Screenshot takes a screenshot of a URL.
func (c *Client) Screenshot(url string, opts *ScreenshotOptions) ([]byte, error) {
	payload := map[string]interface{}{"url": url}

	if opts != nil {
		if opts.Width > 0 {
			payload["width"] = opts.Width
		}
		if opts.Height > 0 {
			payload["height"] = opts.Height
		}
		if opts.FullPage {
			payload["full_page"] = opts.FullPage
		}
		if opts.Format != "" {
			payload["format"] = opts.Format
		}
		if opts.Quality > 0 {
			payload["quality"] = opts.Quality
		}
		if opts.Delay > 0 {
			payload["delay"] = opts.Delay
		}
		if opts.Mockup != "" {
			payload["mockup"] = opts.Mockup
		}
		if opts.Selector != "" {
			payload["selector"] = opts.Selector
		}
		if opts.DeviceScaleFactor > 0 {
			payload["device_scale_factor"] = opts.DeviceScaleFactor
		}
		if opts.DarkMode {
			payload["dark_mode"] = opts.DarkMode
		}
		if opts.CustomCSS != "" {
			payload["custom_css"] = opts.CustomCSS
		}
		if opts.CustomJS != "" {
			payload["custom_js"] = opts.CustomJS
		}
		if opts.Headers != nil {
			payload["headers"] = opts.Headers
		}
		if opts.UserAgent != "" {
			payload["user_agent"] = opts.UserAgent
		}
		if opts.Cookies != nil {
			payload["cookies"] = opts.Cookies
		}
		if opts.WaitForSelector != "" {
			payload["wait_for_selector"] = opts.WaitForSelector
		}
		if opts.ClickSelector != "" {
			payload["click_selector"] = opts.ClickSelector
		}
		if opts.HideSelectors != nil {
			payload["hide_selectors"] = opts.HideSelectors
		}
		if opts.Geolocation != nil {
			payload["geolocation"] = opts.Geolocation
		}
		if opts.Timezone != "" {
			payload["timezone"] = opts.Timezone
		}
		if opts.BlockAds {
			payload["block_ads"] = opts.BlockAds
		}
	}

	resp, err := c.doRequest("/v1/screenshot", payload)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()

	return io.ReadAll(resp.Body)
}

// Render renders HTML/CSS to an image.
func (c *Client) Render(html string, opts *RenderOptions) ([]byte, error) {
	payload := map[string]interface{}{"html": html}

	if opts != nil {
		if opts.CSS != "" {
			payload["css"] = opts.CSS
		}
		if opts.Width > 0 {
			payload["width"] = opts.Width
		}
		if opts.Height > 0 {
			payload["height"] = opts.Height
		}
		if opts.Format != "" {
			payload["format"] = opts.Format
		}
		if opts.DeviceScaleFactor > 0 {
			payload["device_scale_factor"] = opts.DeviceScaleFactor
		}
		if opts.CustomJS != "" {
			payload["custom_js"] = opts.CustomJS
		}
	}

	resp, err := c.doRequest("/v1/render", payload)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()

	return io.ReadAll(resp.Body)
}

// Metadata extracts metadata from a URL.
func (c *Client) Metadata(url string, opts *MetadataOptions) (*MetadataResult, error) {
	payload := map[string]interface{}{"url": url}

	if opts != nil && opts.ExtractMarkdown {
		payload["extract_markdown"] = true
	}

	resp, err := c.doRequest("/v1/metadata", payload)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()

	var result MetadataResult
	if err := json.NewDecoder(resp.Body).Decode(&result); err != nil {
		return nil, err
	}

	return &result, nil
}

// Batch takes screenshots of multiple URLs.
func (c *Client) Batch(urls []string, opts *ScreenshotOptions) (*BatchResult, error) {
	options := map[string]interface{}{}

	if opts != nil {
		if opts.Width > 0 {
			options["width"] = opts.Width
		}
		if opts.Height > 0 {
			options["height"] = opts.Height
		}
		if opts.FullPage {
			options["full_page"] = opts.FullPage
		}
		if opts.Format != "" {
			options["format"] = opts.Format
		}
		if opts.Quality > 0 {
			options["quality"] = opts.Quality
		}
		if opts.DarkMode {
			options["dark_mode"] = opts.DarkMode
		}
		if opts.BlockAds {
			options["block_ads"] = opts.BlockAds
		}
	}

	payload := map[string]interface{}{
		"urls":    urls,
		"options": options,
	}

	resp, err := c.doRequest("/v1/batch", payload)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()

	var result BatchResult
	if err := json.NewDecoder(resp.Body).Decode(&result); err != nil {
		return nil, err
	}

	return &result, nil
}

// Diff compares two URLs visually.
func (c *Client) Diff(urlA, urlB string, opts *DiffOptions) (*DiffResult, error) {
	payload := map[string]interface{}{
		"url_a": urlA,
		"url_b": urlB,
	}

	if opts != nil {
		if opts.Width > 0 {
			payload["width"] = opts.Width
		}
		if opts.Height > 0 {
			payload["height"] = opts.Height
		}
	}

	resp, err := c.doRequest("/v1/diff", payload)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()

	image, err := io.ReadAll(resp.Body)
	if err != nil {
		return nil, err
	}

	var percentage float64
	if pct := resp.Header.Get("X-Diff-Percentage"); pct != "" {
		fmt.Sscanf(pct, "%f", &percentage)
	}

	return &DiffResult{
		Image:      image,
		Percentage: percentage,
	}, nil
}
