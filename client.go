// Package wappalyzer provides a client for Wappalyzer API v3.
package wappalyzer

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"strings"
	"time"
)

type Client struct {
	key  string
	base string
	http *http.Client
}

// New returns a client for the public API. Use an empty key for anonymous calls.
func New(key string) *Client {
	return &Client{key: key, base: "https://api.wappalyzer.com/v3", http: &http.Client{
		Timeout:       45 * time.Second,
		CheckRedirect: func(*http.Request, []*http.Request) error { return http.ErrUseLastResponse },
	}}
}

type Options struct {
	IdempotencyKey   string
	QuoteID          string
	PaymentToken     string
	PaymentSignature string
}

type Response struct {
	Status  int
	Headers http.Header
	Data    map[string]any
}

type APIError struct{ *Response }

func (e *APIError) Error() string { return fmt.Sprintf("Wappalyzer returned HTTP %d", e.Status) }

func (c *Client) request(ctx context.Context, method, path string, query url.Values, body map[string]any, options *Options) (*Response, error) {
	var reader io.Reader
	if method == "POST" {
		if body == nil {
			return nil, fmt.Errorf("request body required")
		}
		data, err := json.Marshal(body)
		if err != nil {
			return nil, err
		}
		reader = bytes.NewReader(data)
	}
	if len(query) > 0 {
		path += "?" + query.Encode()
	}
	req, err := http.NewRequestWithContext(ctx, method, c.base+path, reader)
	if err != nil {
		return nil, err
	}
	req.Header.Set("Accept", "application/json")
	if reader != nil {
		req.Header.Set("Content-Type", "application/json")
	}
	if c.key != "" {
		req.Header.Set("Authorization", "Bearer "+c.key)
	}
	if options != nil {
		for k, v := range map[string]string{"Idempotency-Key": options.IdempotencyKey, "Wappalyzer-Quote-Id": options.QuoteID, "Payment-Signature": options.PaymentSignature, "Wappalyzer-Payment-Token": options.PaymentToken} {
			if v != "" {
				req.Header.Set(k, v)
			}
		}
	}
	res, err := c.http.Do(req)
	if err != nil {
		return nil, err
	}
	defer res.Body.Close()
	result := &Response{Status: res.StatusCode, Headers: res.Header}
	decoder := json.NewDecoder(res.Body)
	decoder.UseNumber()
	err = decoder.Decode(&result.Data)
	if res.StatusCode < 200 || res.StatusCode >= 300 {
		return nil, &APIError{result}
	}
	if err != nil {
		return nil, err
	}
	return result, nil
}

func replaceSegment(path, key, value string) (string, error) {
	if value == "" || value == "." || value == ".." {
		return "", fmt.Errorf("invalid %s", key)
	}
	return strings.Replace(path, "{"+key+"}", url.PathEscape(value), 1), nil
}

// GetOpenApiSpec: Retrieve the machine-readable OpenAPI 3.1 specification
func (c *Client) GetOpenApiSpec(ctx context.Context, options *Options) (*Response, error) {
	return c.request(ctx, "GET", "/openapi.json", nil, nil, options)
}

// ListTechnologies: List or search detected technologies in the public catalog
func (c *Client) ListTechnologies(ctx context.Context, query url.Values, options *Options) (*Response, error) {
	return c.request(ctx, "GET", "/technologies", query, nil, options)
}

// ListCategories: List technology categories in the public catalog
func (c *Client) ListCategories(ctx context.Context, options *Options) (*Response, error) {
	return c.request(ctx, "GET", "/categories", nil, nil, options)
}

// CreateQuote: Price any billable v3 operation before spending credits or cash
func (c *Client) CreateQuote(ctx context.Context, body map[string]any, options *Options) (*Response, error) {
	return c.request(ctx, "POST", "/quotes", nil, body, options)
}

// SearchCompanies: Search companies by name or brand to discover candidate websites
func (c *Client) SearchCompanies(ctx context.Context, body map[string]any, options *Options) (*Response, error) {
	return c.request(ctx, "POST", "/companies/search", nil, body, options)
}

// ResolveCompany: Resolve one company name to its best-matching primary hostname
func (c *Client) ResolveCompany(ctx context.Context, body map[string]any, options *Options) (*Response, error) {
	return c.request(ctx, "POST", "/companies/resolve", nil, body, options)
}

// CreateLookup: Look up technologies and enrichment for one or more websites (stored or live)
func (c *Client) CreateLookup(ctx context.Context, body map[string]any, options *Options) (*Response, error) {
	return c.request(ctx, "POST", "/lookups", nil, body, options)
}

// GetWebsiteHistory: Retrieve dated technology change history and detection evidence for a website
func (c *Client) GetWebsiteHistory(ctx context.Context, host string, query url.Values, options *Options) (*Response, error) {
	path, err := replaceSegment("/websites/{host}/history", "host", host)
	if err != nil {
		return nil, err
	}
	return c.request(ctx, "GET", path, query, nil, options)
}

// ListDomainSubdomains: List observed website-serving subdomains for a domain
func (c *Client) ListDomainSubdomains(ctx context.Context, domain string, query url.Values, options *Options) (*Response, error) {
	path, err := replaceSegment("/domains/{domain}/subdomains", "domain", domain)
	if err != nil {
		return nil, err
	}
	return c.request(ctx, "GET", path, query, nil, options)
}

// VerifyEmails: Verify one or more email addresses via SMTP checks
func (c *Client) VerifyEmails(ctx context.Context, body map[string]any, options *Options) (*Response, error) {
	return c.request(ctx, "POST", "/verify", nil, body, options)
}

// QueryAudience: Count a v5 audience (0 credits) or pull metered rows (1 credit/row, min 10)
func (c *Client) QueryAudience(ctx context.Context, body map[string]any, options *Options) (*Response, error) {
	return c.request(ctx, "POST", "/audiences/query", nil, body, options)
}

// BreakdownAudience: Compute a single-dimension distribution breakdown for a v5 audience (1 credit)
func (c *Client) BreakdownAudience(ctx context.Context, body map[string]any, options *Options) (*Response, error) {
	return c.request(ctx, "POST", "/audiences/breakdown", nil, body, options)
}

// CreateExport: Start an asynchronous snapshot-pinned audience export (1 credit/row, min 10)
func (c *Client) CreateExport(ctx context.Context, body map[string]any, options *Options) (*Response, error) {
	return c.request(ctx, "POST", "/exports", nil, body, options)
}

// GetJob: Poll status and fetch results for an asynchronous v3 job
func (c *Client) GetJob(ctx context.Context, id string, options *Options) (*Response, error) {
	path, err := replaceSegment("/jobs/{id}", "id", id)
	if err != nil {
		return nil, err
	}
	return c.request(ctx, "GET", path, nil, nil, options)
}

// ListWorkflowEvents: Read Watchlist changes and completed lead list export events
func (c *Client) ListWorkflowEvents(ctx context.Context, query url.Values, options *Options) (*Response, error) {
	return c.request(ctx, "GET", "/events", query, nil, options)
}

// GetCreditBalance: Read remaining API credits, wallet credits, effective access rail, and per-key monthly cap
func (c *Client) GetCreditBalance(ctx context.Context, options *Options) (*Response, error) {
	return c.request(ctx, "GET", "/credits/balance", nil, nil, options)
}

// GetOrder: Poll an accountless `402` order using its `ordtok_...` capability token
func (c *Client) GetOrder(ctx context.Context, id string, options *Options) (*Response, error) {
	path, err := replaceSegment("/orders/{id}", "id", id)
	if err != nil {
		return nil, err
	}
	return c.request(ctx, "GET", path, nil, nil, options)
}
