package traust

// Bindings over the generated client: bearer-token auth, bounded retries on transient
// failures, typed problem errors and cursor paging. calls.gen.go builds the `(T, error)` calls
// and `…All` iterators on top of these.

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"iter"
	"net/http"
	"net/url"
	"os"
	"strings"
	"time"
)

// TokenSource supplies the bearer token for each request.
type TokenSource interface {
	BearerToken(ctx context.Context) (string, error)
}

// FileTokenSource reads the token file on every request, so projected
// service-account tokens rotate (hourly, by default) without a restart.
type FileTokenSource struct {
	Path string
}

func (s FileTokenSource) BearerToken(_ context.Context) (string, error) {
	raw, err := os.ReadFile(s.Path)
	if err != nil {
		return "", fmt.Errorf("reading token file %s: %w", s.Path, err)
	}
	token := strings.TrimSpace(string(raw))
	if token == "" {
		return "", fmt.Errorf("token file %s is empty", s.Path)
	}
	return token, nil
}

// StaticToken is a fixed bearer token, for scripts, local development and tests; services
// use FileTokenSource so rotated tokens are picked up.
type StaticToken string

func (t StaticToken) BearerToken(_ context.Context) (string, error) {
	if strings.TrimSpace(string(t)) == "" {
		return "", errors.New("traust: static token is empty")
	}
	return string(t), nil
}

// Config configures a Client. Tokens and exactly one of BaseURL or Roles are required;
// the rest have defaults.
type Config struct {
	BaseURL string
	Tokens  TokenSource

	// Roles sends each call to the URL of the role that serves it, for a core deployed
	// by role. It must set ServingRoleQuery, ServingRoleCommand and ServingRoleOps;
	// BaseURL must be empty.
	Roles map[ServingRole]string

	HTTPClient *http.Client     // optional; default http.DefaultClient wrapped with retries
	Retries    int              // attempts beyond the first; default 2
	Backoff    time.Duration    // between retries; default 250ms, doubling
	Now        func() time.Time // clock for tests; default time.Now
}

// Client is traust-core's client: every operation as a `(T, error)` call and every paged listing
// as an `…All` iterator, with auth, retries and typed errors.
type Client struct {
	*ClientWithResponses
}

// NewClient validates cfg and connects to traust-core, one URL for everything (BaseURL)
// or one URL per serving role (Roles).
func NewClient(cfg Config) (*Client, error) {
	if cfg.BaseURL == "" && len(cfg.Roles) == 0 {
		return nil, errors.New("traust: BaseURL is required when Roles is not set")
	}
	if cfg.BaseURL != "" && len(cfg.Roles) > 0 {
		return nil, errors.New("traust: set BaseURL or Roles, not both")
	}
	if cfg.Tokens == nil {
		return nil, errors.New("traust: Tokens is required")
	}
	if cfg.Retries < 0 {
		return nil, fmt.Errorf("traust: Retries must not be negative, got %d", cfg.Retries)
	}
	if cfg.Retries == 0 {
		cfg.Retries = 2
	}
	if cfg.Backoff == 0 {
		cfg.Backoff = 250 * time.Millisecond
	}
	now := cfg.Now
	if now == nil {
		now = time.Now
	}
	httpClient := cfg.HTTPClient
	if httpClient == nil {
		httpClient = http.DefaultClient
	}
	inner := httpClient.Transport
	if inner == nil {
		inner = http.DefaultTransport
	}
	// Copy the caller's client and replace only the transport, so
	// CheckRedirect, Jar and the rest survive; building a fresh client here
	// used to drop them (a caller's ErrUseLastResponse policy was silently
	// ignored and redirects followed).
	wrapped := *httpClient
	wrapped.Transport = &retryTransport{base: inner, retries: cfg.Retries, backoff: cfg.Backoff, now: now}
	httpClient = &wrapped
	server := cfg.BaseURL
	var router *roleRouter
	if len(cfg.Roles) > 0 {
		r, err := newRoleRouter(cfg.Roles)
		if err != nil {
			return nil, err
		}
		router = r
		server = r.urls[ServingRoleQuery].String()
	}
	editor := func(ctx context.Context, req *http.Request) error {
		if router != nil {
			if err := router.route(req); err != nil {
				return err
			}
		}
		token, err := cfg.Tokens.BearerToken(ctx)
		if err != nil {
			return fmt.Errorf("traust: bearer token: %w", err)
		}
		req.Header.Set("Authorization", "Bearer "+token)
		return nil
	}
	generated, err := NewClientWithResponses(server, WithRequestEditorFn(editor), WithHTTPClient(httpClient))
	if err != nil {
		return nil, fmt.Errorf("traust: building client: %w", err)
	}
	return &Client{ClientWithResponses: generated}, nil
}

// roleRouter rewrites each request onto the URL of the role that serves it, resolved from
// the generated table (roles.gen.go). The client builds every request from the query
// role's URL, so its path prefix is stripped before matching and the target's is applied.
type roleRouter struct {
	prefix string                   // the query role URL's path prefix, without a trailing slash
	urls   map[ServingRole]*url.URL // one absolute URL per serving role
}

// newRoleRouter validates a Roles map: every serving role named, no unknown role, each URL
// absolute like BaseURL.
func newRoleRouter(roles map[ServingRole]string) (*roleRouter, error) {
	urls := make(map[ServingRole]*url.URL, len(roles))
	for role, raw := range roles {
		switch role {
		case ServingRoleQuery, ServingRoleCommand, ServingRoleOps:
		default:
			return nil, fmt.Errorf("traust: Roles names %q, a role core does not serve", string(role))
		}
		parsed, err := parseURL(raw)
		if err != nil {
			return nil, fmt.Errorf("traust: Roles[%s]: %w", role, err)
		}
		urls[role] = parsed
	}
	for _, role := range []ServingRole{ServingRoleQuery, ServingRoleCommand, ServingRoleOps} {
		if _, ok := urls[role]; !ok {
			return nil, fmt.Errorf("traust: Roles must set %s when set at all", role)
		}
	}
	return &roleRouter{prefix: strings.TrimSuffix(urls[ServingRoleQuery].EscapedPath(), "/"), urls: urls}, nil
}

// parseURL parses one configured URL, rejecting what cannot carry a request.
func parseURL(raw string) (*url.URL, error) {
	if raw == "" {
		return nil, errors.New("URL is empty")
	}
	parsed, err := url.Parse(raw)
	if err != nil {
		return nil, err
	}
	if parsed.Scheme == "" || parsed.Host == "" {
		return nil, fmt.Errorf("%s is not an absolute URL", raw)
	}
	return parsed, nil
}

// route rewrites req's scheme, host and path prefix onto its role's URL. A route the
// table doesn't know is refused, never sent to a guess; `every` (health, identity) goes
// to the query URL.
func (r *roleRouter) route(req *http.Request) error {
	rest := strings.TrimPrefix(req.URL.EscapedPath(), r.prefix)
	matched, ok := routeRoleFor(routeRoles, req.Method, rest)
	if !ok {
		return fmt.Errorf("traust: no serving role for %s %s", req.Method, rest)
	}
	role := matched.Role
	if role == roleEvery {
		role = ServingRoleQuery
	}
	target, ok := r.urls[role]
	if !ok {
		return fmt.Errorf("traust: no URL configured for role %s", role)
	}
	// Escaped forms in and out, so a percent-escaped path parameter survives untouched.
	path := strings.TrimSuffix(target.EscapedPath(), "/") + rest
	decoded, err := url.PathUnescape(path)
	if err != nil {
		return fmt.Errorf("traust: routing %s %s: %w", req.Method, rest, err)
	}
	req.URL.Scheme = target.Scheme
	req.URL.Host = target.Host
	req.URL.Path = decoded
	req.URL.RawPath = ""
	if req.URL.EscapedPath() != path {
		req.URL.RawPath = path
	}
	return nil
}

// routeRoleFor finds the operation that serves a method and path: templates are matched
// segment by segment, a {param} matching one segment, and the most specific match — the
// one with the most literal segments — wins. Two equally specific matches that disagree
// on the role are refused rather than guessed.
func routeRoleFor(table []routeRole, method, path string) (routeRole, bool) {
	var best routeRole
	literals := -1
	for _, r := range table {
		if r.Method != method || !matchPath(r.Path, path) {
			continue
		}
		specific := literalSegments(r.Path)
		switch {
		case specific > literals:
			best, literals = r, specific
		case specific == literals && r.Role != best.Role:
			return routeRole{}, false
		}
	}
	return best, literals >= 0
}

// literalSegments counts a template's literal (non-{param}) segments.
func literalSegments(template string) int {
	count := 0
	for _, segment := range strings.Split(template, "/") {
		if !strings.HasPrefix(segment, "{") {
			count++
		}
	}
	return count
}

func matchPath(template, path string) bool {
	segments, given := strings.Split(template, "/"), strings.Split(path, "/")
	if len(segments) != len(given) {
		return false
	}
	for i, want := range segments {
		if want == given[i] {
			continue
		}
		if len(want) > 2 && strings.HasPrefix(want, "{") && strings.HasSuffix(want, "}") && given[i] != "" {
			continue
		}
		return false
	}
	return true
}

// ProblemError reports a non-retryable failed response. Problem carries the
// RFC 7807 document when the server sent one; otherwise Body holds the raw
// response.
type ProblemError struct {
	StatusCode int
	Problem    *Problem
	Body       string
}

func (e *ProblemError) Error() string {
	if e.Problem != nil {
		detail := e.Problem.Detail
		if detail == "" {
			detail = e.Problem.Title
		}
		request := ""
		if e.Problem.RequestId != "" {
			request = " (request " + e.Problem.RequestId + ")"
		}
		return fmt.Sprintf("traust-core: %d %s: %s%s", e.StatusCode, e.Problem.Title, detail, request)
	}
	return fmt.Sprintf("traust-core: HTTP %d", e.StatusCode)
}

// CheckResponse returns nil for a 2xx response, otherwise its *ProblemError: the RFC 7807
// document when the server sent one, else the raw body.
func CheckResponse(statusCode int, body []byte, contentType string) error {
	if statusCode >= 200 && statusCode < 300 {
		return nil
	}
	out := &ProblemError{StatusCode: statusCode, Body: string(body)}
	if strings.Contains(contentType, "application/problem+json") || bytes.HasPrefix(bytes.TrimSpace(body), []byte("{")) {
		var problem Problem
		if err := json.Unmarshal(body, &problem); err == nil && problem.Title != "" {
			out.Problem = &problem
		}
	}
	return out
}

func checkRefusal(response *http.Response) error {
	if response.StatusCode >= 200 && response.StatusCode < 300 {
		return nil
	}
	defer func() { _ = response.Body.Close() }()
	body, err := io.ReadAll(response.Body)
	refusal := CheckResponse(response.StatusCode, body, response.Header.Get("Content-Type"))
	if err != nil {
		return errors.Join(refusal, fmt.Errorf("traust-core: reading refusal body: %w", err))
	}
	return refusal
}

// Decode returns a generated response's decoded body, or its *ProblemError when core refused.
// The generated calls use it.
func Decode[T any](response *http.Response, body []byte, value *T) (*T, error) {
	if err := CheckResponse(response.StatusCode, body, response.Header.Get("Content-Type")); err != nil {
		return nil, err
	}
	if value == nil || bytes.Equal(bytes.TrimSpace(body), []byte("null")) {
		return nil, fmt.Errorf("traust-core: HTTP %d without a JSON body", response.StatusCode)
	}
	return value, nil
}

// retryTransport retries idempotent requests (GET/HEAD) on 429 and
// 502/503/504 and on transport errors, at most retries extra attempts with
// doubling backoff. Other methods and statuses pass through untouched.
type retryTransport struct {
	base    http.RoundTripper
	retries int
	backoff time.Duration
	now     func() time.Time
}

func (t *retryTransport) RoundTrip(req *http.Request) (*http.Response, error) {
	retryable := req.Method == http.MethodGet || req.Method == http.MethodHead
	var resp *http.Response
	var err error
	for attempt := 0; ; attempt++ {
		// The body of a GET/HEAD is nil or already consumed safely; replay
		// by reference is fine for idempotent requests.
		resp, err = t.base.RoundTrip(req)
		if !retryable || attempt >= t.retries {
			break
		}
		if err == nil && resp.StatusCode != http.StatusTooManyRequests &&
			resp.StatusCode != http.StatusBadGateway &&
			resp.StatusCode != http.StatusServiceUnavailable &&
			resp.StatusCode != http.StatusGatewayTimeout {
			break
		}
		if resp != nil {
			_, _ = io.Copy(io.Discard, resp.Body)
			_ = resp.Body.Close()
			resp = nil
		}
		select {
		case <-req.Context().Done():
			return nil, req.Context().Err()
		case <-time.After(t.backoff << attempt):
		}
	}
	return resp, err
}

// pages iterates a cursor-paged listing, one fetch per page, until core returns no next cursor.
func pages[T any](fetch func(cursor *string) ([]T, *string, error), start *string) iter.Seq2[T, error] {
	return func(yield func(T, error) bool) {
		cursor := start
		for {
			items, next, err := fetch(cursor)
			if err != nil {
				var zero T
				yield(zero, err)
				return
			}
			for _, item := range items {
				if !yield(item, nil) {
					return
				}
			}
			if next == nil || *next == "" {
				return
			}
			cursor = next
		}
	}
}
