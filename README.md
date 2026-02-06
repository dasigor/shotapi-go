# ShotAPI Go SDK

Official Go SDK for [ShotAPI](https://shotapi.net) - The Screenshot & Rendering API.

## Installation

```bash
go get github.com/dasigor/shotapi-go
```

## Quick Start

```go
package main

import (
    "log"
    "os"

    shotapi "github.com/dasigor/shotapi-go"
)

func main() {
    client := shotapi.NewClient("sk_your_api_key")

    // Take a screenshot
    image, err := client.Screenshot("https://example.com", nil)
    if err != nil {
        log.Fatal(err)
    }

    os.WriteFile("screenshot.png", image, 0644)
}
```

## Usage Examples

### Basic Screenshot

```go
client := shotapi.NewClient("sk_your_api_key")

// Simple screenshot
image, _ := client.Screenshot("https://stripe.com", nil)

// Full-page screenshot with options
image, _ := client.Screenshot("https://github.com", &shotapi.ScreenshotOptions{
    FullPage: true,
    Format:   "png",
    Width:    1920,
    Height:   1080,
})

// Dark mode with retina
image, _ := client.Screenshot("https://example.com", &shotapi.ScreenshotOptions{
    DarkMode:          true,
    DeviceScaleFactor: 2,
    BlockAds:          true,
})
```

### Device Mockups

```go
// iPhone mockup
image, _ := client.Screenshot("https://example.com", &shotapi.ScreenshotOptions{
    Mockup: "iphone",
})

// MacBook mockup
image, _ := client.Screenshot("https://example.com", &shotapi.ScreenshotOptions{
    Mockup: "macbook",
})
```

### HTML to Image

```go
html := `
<div style="padding: 40px; background: linear-gradient(135deg, #667eea 0%, #764ba2 100%);">
    <h1 style="color: white; font-family: sans-serif;">Hello World!</h1>
</div>
`

image, _ := client.Render(html, &shotapi.RenderOptions{
    Width:  800,
    Height: 400,
})
```

### Metadata Extraction

```go
// Get page metadata
meta, _ := client.Metadata("https://github.com", nil)
fmt.Println(meta.Title)
fmt.Println(meta.Description)
fmt.Println(meta.OGImage)

// With markdown content
meta, _ := client.Metadata("https://example.com", &shotapi.MetadataOptions{
    ExtractMarkdown: true,
})
fmt.Println(meta.Markdown)
```

### Batch Screenshots

```go
urls := []string{
    "https://google.com",
    "https://github.com",
    "https://stripe.com",
}

result, _ := client.Batch(urls, &shotapi.ScreenshotOptions{
    Format:   "png",
    FullPage: true,
})

for _, item := range result.Results {
    fmt.Printf("%s -> %s\n", item.URL, item.Filename)
}
```

### Visual Diff

```go
result, _ := client.Diff(
    "https://example.com",
    "https://example.org",
    &shotapi.DiffOptions{Width: 1280, Height: 720},
)

fmt.Printf("Pages differ by %.2f%%\n", result.Percentage)
os.WriteFile("diff.png", result.Image, 0644)
```

### Advanced Options

```go
image, _ := client.Screenshot("https://example.com", &shotapi.ScreenshotOptions{
    Width:           1280,
    Height:          720,
    FullPage:        true,
    Format:          "png",
    Delay:           2,
    DarkMode:        true,
    DeviceScaleFactor: 2,
    CustomCSS:       "body { font-family: 'Comic Sans MS' !important; }",
    CustomJS:        "document.querySelector('.popup').remove()",
    WaitForSelector: ".content-loaded",
    ClickSelector:   ".accept-cookies",
    HideSelectors:   []string{".ad-banner", ".newsletter-popup"},
    BlockAds:        true,
    Headers:         map[string]string{"Authorization": "Bearer token"},
    Cookies: []shotapi.Cookie{
        {Name: "session", Value: "abc123", Domain: "example.com"},
    },
    Geolocation: &shotapi.Geolocation{
        Latitude:  40.7128,
        Longitude: -74.0060,
    },
    Timezone: "America/New_York",
})
```

## Error Handling

```go
image, err := client.Screenshot("https://example.com", nil)
if err != nil {
    if apiErr, ok := err.(*shotapi.APIError); ok {
        switch apiErr.StatusCode {
        case 401:
            log.Println("Invalid API key")
        case 403:
            log.Println("Feature not available on your plan")
        case 429:
            log.Println("Rate limit exceeded")
        default:
            log.Printf("API error: %s\n", apiErr.Message)
        }
    } else {
        log.Printf("Network error: %v\n", err)
    }
}
```

## Configuration

```go
client := shotapi.NewClient("sk_your_api_key").
    WithBaseURL("https://shotapi.net").
    WithTimeout(120 * time.Second)
```

## Links

- [Documentation](https://shotapi.net/docs-page)
- [Pricing](https://shotapi.net/pricing)
- [Dashboard](https://shotapi.net/dashboard)

## License

MIT License
