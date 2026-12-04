package g2_test

import (
	"errors"
	"net/url"
	"testing"

	laravel "go.laravel.com"
	"go.laravel.com/httpclienttest"
	"go.laravel.com/laraveltest"

	g2 "github.com/jeffersongoncalves/laravel-go-g2"
)

func newApp(t *testing.T) *laraveltest.Client {
	t.Helper()
	return laraveltest.New(t, laravel.Options{Packages: []laravel.Package{g2.New()}},
		laraveltest.Env(map[string]string{"G2_API_TOKEN": "secret"}))
}

func TestFiltersAndPagination(t *testing.T) {
	client := newApp(t)
	fake := httpclienttest.New(client).Respond("*", httpclienttest.JSON(map[string]any{"data": []any{}}))
	g := g2.From(client.Context())

	if _, err := g.Reviews(client.Context(), "prod-1", "", g2.Page{Number: 2, Size: 10}); err != nil {
		t.Fatal(err)
	}
	fake.AssertSent(func(req *httpclienttest.Request) bool {
		u, err := url.Parse(req.URL)
		if err != nil {
			return false
		}
		q := u.Query()
		return u.Path == "/api/v1/survey-responses" &&
			q.Get("filter[product_id]") == "prod-1" && !q.Has("filter[state]") &&
			q.Get("page[number]") == "2" && q.Get("page[size]") == "10" &&
			req.HasHeader("Authorization", "Token token=secret") &&
			req.HasHeader("Accept", "application/vnd.api+json")
	})

	if _, err := g.Product(client.Context(), "p 1"); err != nil {
		t.Fatal(err)
	}
	fake.AssertSent(func(req *httpclienttest.Request) bool {
		return req.URL == "https://data.g2.com/api/v1/products/p%201"
	})
}

func TestErrorsUseJSONAPIErrors(t *testing.T) {
	client := newApp(t)
	httpclienttest.New(client).
		Respond("*/products/*", httpclienttest.JSON(map[string]any{"errors": []any{map[string]any{"title": "Not Found"}}}).WithStatus(404)).
		Respond("*/reports*", httpclienttest.JSON(map[string]any{"errors": []any{map[string]any{"detail": "Token invalid", "title": "Unauthorized"}}}).WithStatus(401))
	g := g2.From(client.Context())

	var apiErr *g2.APIError
	_, err := g.Product(client.Context(), "x")
	if !errors.As(err, &apiErr) || apiErr.Status != 404 || apiErr.Message != "Not Found" {
		t.Errorf("err = %v", err)
	}
	_, err = g.Reports(client.Context(), g2.Page{})
	if !errors.As(err, &apiErr) || apiErr.Status != 401 || apiErr.Message != "Token invalid" {
		t.Errorf("err = %v", err)
	}
}
