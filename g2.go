// Package g2 is a G2 (data.g2.com) API client for Laravel for Go: reviews, products, reports,
// competitor comparisons, categories and buyer-intent tracking.
package g2

import (
	"context"
	"encoding/json"
	"fmt"
	"net/url"
	"strconv"
	"strings"

	laravel "go.laravel.com"
	"go.laravel.com/httpclient"
)

// Config holds the package settings, read from G2_* env vars.
type Config struct {
	Token   string // G2_API_TOKEN, sent as "Authorization: Token token=..."
	BaseURL string // G2_BASE_URL, default https://data.g2.com/api/v1
}

// DefaultConfig is the config without env vars.
func DefaultConfig() Config {
	return Config{BaseURL: "https://data.g2.com/api/v1"}
}

// Page is JSON:API pagination; zero values mean page 1, 25 per page.
type Page struct {
	Number int
	Size   int
}

// APIError is a non-2xx answer: errors[0].detail, else errors[0].title, else the body, else
// a generic text.
type APIError struct {
	Status  int
	Message string
}

func (e *APIError) Error() string {
	return fmt.Sprintf("g2 API error (%d): %s", e.Status, e.Message)
}

// G2 is the package and the client.
type G2 struct {
	configure []func(cfg *Config)
	config    Config
}

// New returns the package. Configure functions run after the env is read.
func New(configure ...func(cfg *Config)) *G2 {
	return &G2{configure: configure}
}

// WithConfig returns a client for cfg, without the package's env reading.
func WithConfig(cfg Config) *G2 {
	return &G2{config: cfg}
}

// Register reads G2_* and installs the client.
func (g *G2) Register(app *laravel.Registrar) error {
	env := app.Env()
	cfg := DefaultConfig()
	cfg.Token = env.String("G2_API_TOKEN", "")
	cfg.BaseURL = env.String("G2_BASE_URL", cfg.BaseURL)
	for _, configure := range g.configure {
		configure(&cfg)
	}
	g.config = cfg
	app.Services(g)
	return nil
}

// From returns the G2 installed on ctx's application.
func From(ctx context.Context) *G2 {
	return laravel.ServicesOf[*G2](ctx)
}

func errorMessage(body []byte, status int) string {
	var data struct {
		Errors []struct {
			Detail any `json:"detail"`
			Title  any `json:"title"`
		} `json:"errors"`
	}
	if json.Unmarshal(body, &data) == nil && len(data.Errors) > 0 {
		for _, value := range []any{data.Errors[0].Detail, data.Errors[0].Title} {
			if text, ok := value.(string); ok {
				return text
			}
		}
	}
	if len(body) > 0 {
		return string(body)
	}
	return fmt.Sprintf("G2 API request failed with status %d.", status)
}

// Get sends a GET to any endpoint and decodes the JSON:API document.
func (g *G2) Get(ctx context.Context, uri string, query url.Values) (any, error) {
	client := httpclient.BaseURL(strings.TrimRight(g.config.BaseURL, "/")).
		Header("Authorization", "Token token="+g.config.Token).
		Header("Content-Type", "application/vnd.api+json").
		Header("Accept", "application/vnd.api+json")
	if len(query) > 0 {
		client = client.Query(query)
	}
	res, err := client.Get(ctx, uri)
	if err != nil {
		return nil, err
	}
	if res.Failed() {
		return nil, &APIError{Status: res.Status, Message: errorMessage(res.Body, res.Status)}
	}
	var decoded any
	_ = json.Unmarshal(res.Body, &decoded)
	if decoded == nil {
		decoded = map[string]any{}
	}
	return decoded, nil
}

// query builds page[...] plus the non-empty filter[...] values (key, value pairs).
func query(page Page, filters ...string) url.Values {
	values := url.Values{}
	for i := 0; i+1 < len(filters); i += 2 {
		if filters[i+1] != "" {
			values.Set("filter["+filters[i]+"]", filters[i+1])
		}
	}
	number, size := page.Number, page.Size
	if number < 1 {
		number = 1
	}
	if size < 1 {
		size = 25
	}
	values.Set("page[number]", strconv.Itoa(number))
	values.Set("page[size]", strconv.Itoa(size))
	return values
}

func item(path, id string) string { return path + "/" + url.PathEscape(id) }

// Reviews lists survey responses, optionally for one product and state.
func (g *G2) Reviews(ctx context.Context, productID, state string, page Page) (any, error) {
	return g.Get(ctx, "/survey-responses", query(page, "product_id", productID, "state", state))
}

// Review gets one survey response.
func (g *G2) Review(ctx context.Context, id string) (any, error) {
	return g.Get(ctx, item("/survey-responses", id), nil)
}

// Products lists products, optionally by name.
func (g *G2) Products(ctx context.Context, name string, page Page) (any, error) {
	return g.Get(ctx, "/products", query(page, "name", name))
}

// Product gets one product.
func (g *G2) Product(ctx context.Context, id string) (any, error) {
	return g.Get(ctx, item("/products", id), nil)
}

// Reports lists reports.
func (g *G2) Reports(ctx context.Context, page Page) (any, error) {
	return g.Get(ctx, "/reports", query(page))
}

// Report gets one report.
func (g *G2) Report(ctx context.Context, id string) (any, error) {
	return g.Get(ctx, item("/reports", id), nil)
}

// Competitors lists competitor comparisons for a product.
func (g *G2) Competitors(ctx context.Context, productID string, page Page) (any, error) {
	return g.Get(ctx, "/competitor-comparisons", query(page, "product_id", productID))
}

// Categories lists categories, optionally by name.
func (g *G2) Categories(ctx context.Context, name string, page Page) (any, error) {
	return g.Get(ctx, "/categories", query(page, "name", name))
}

// Category gets one category.
func (g *G2) Category(ctx context.Context, id string) (any, error) {
	return g.Get(ctx, item("/categories", id), nil)
}

// Visitors lists buyer-intent tracking events, optionally between two dates (YYYY-MM-DD).
func (g *G2) Visitors(ctx context.Context, startDate, endDate string, page Page) (any, error) {
	return g.Get(ctx, "/tracking-events", query(page, "start_date", startDate, "end_date", endDate))
}
