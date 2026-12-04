![Laravel Go G2](banners/laravel-go-g2.png)

# Laravel Go G2

[![Release](https://img.shields.io/github/v/release/jeffersongoncalves/laravel-go-g2?style=flat-square)](https://github.com/jeffersongoncalves/laravel-go-g2/releases)
[![Tests](https://img.shields.io/github/actions/workflow/status/jeffersongoncalves/laravel-go-g2/tests.yml?branch=main&label=tests&style=flat-square)](https://github.com/jeffersongoncalves/laravel-go-g2/actions/workflows/tests.yml)
[![License](https://img.shields.io/github/license/jeffersongoncalves/laravel-go-g2?style=flat-square)](LICENSE.md)

[G2](https://www.g2.com) API client (data.g2.com) for [Laravel for Go](https://laravel.com/go). It covers:

- reviews (survey responses)
- products
- reports
- competitor comparisons
- categories
- buyer-intent tracking events

The client is built on the framework's HTTP client, so `httpclienttest` fakes work in your tests.

Go port of [jeffersongoncalves/laravel-g2](https://github.com/jeffersongoncalves/laravel-g2).

> Laravel for Go is in beta (0.x). This package follows it and may break with it until 1.0.

## Installation

```bash
go get github.com/jeffersongoncalves/laravel-go-g2
```

```go
import g2 "github.com/jeffersongoncalves/laravel-go-g2"

laravel.Options{
	Packages: []laravel.Package{g2.New()},
}
```

## Configuration

| Env | Default |
|---|---|
| `G2_API_TOKEN` | none (sent as `Authorization: Token token=...`) |
| `G2_BASE_URL` | `https://data.g2.com/api/v1` |

## Usage

```go
func reviews(r *web.Request) *web.Response {
	g := g2.From(r)

	g.Reviews(r, "product-id", "published", g2.Page{Number: 1, Size: 50})
	g.Review(r, "review-id")
	g.Products(r, "Acme", g2.Page{})
	g.Competitors(r, "product-id", g2.Page{})
	g.Categories(r, "", g2.Page{})
	g.Reports(r, g2.Page{})
	g.Visitors(r, "2026-11-01", "2026-11-30", g2.Page{})
	// ...
}
```

- An empty filter string is left out of the request.
- A zero `g2.Page` means page 1 with 25 results per page.
- `g.Get(ctx, uri, query)` reaches any other endpoint.
- `g2.WithConfig(cfg)` builds a client without the package's env reading.

## Errors

Every call returns the decoded JSON:API document (`any`). The PHP package throws `G2Exception`; here you get an error instead:

- `*g2.APIError{Status, Message}` for a non-2xx answer. `Message` is the first of these that exists: `errors[0].detail`, then `errors[0].title`, then the raw body.
- The HTTP client's own errors for transport failures.

## Testing

```bash
go test ./...
```

## License

The MIT License (MIT). See [LICENSE](LICENSE.md).
