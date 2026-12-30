package jenkins

import (
	"context"
	"crypto/tls"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/http/cookiejar"
	"net/url"
	"regexp"
	"strconv"
	"strings"
	"sync"
)

const (
	maxJSONResponseBytes   = 8 * 1024 * 1024
	defaultLogChunkBytes   = 256 * 1024
	maxLogChunkBytes       = 512 * 1024
	maxRedirects           = 10
)

var queueIDRe = regexp.MustCompile(`/queue/item/(\d+)(?:/|$)`)

// Client encapsulates authenticated HTTP communication with a Jenkins Controller
// using Remote Access API.
type Client struct {
	cfg        EndpointConfig
	baseURL    *url.URL
	httpClient *http.Client

	authMu           sync.Mutex
	authMode         string
	jenkinsVersion   string
	crumbEnabled     bool
	crumbField       string
	crumbValue       string
	quietingDown     bool
	connected        bool
	connectedAt      string
	lastErr          string
	activeCookieVals []string
}

// NewClient initializes a hardened Jenkins HTTP client with a cookie jar and
// mandatory same-origin redirect validation.
func NewClient(cfg EndpointConfig) (*Client, error) {
	jar, err := cookiejar.New(nil)
	if err != nil {
		return nil, err
	}
	parsedBase, err := url.Parse(cfg.BaseURL)
	if err != nil {
		return nil, err
	}
	transport := &http.Transport{
		TLSClientConfig: &tls.Config{InsecureSkipVerify: cfg.InsecureTLS}, //nolint:gosec // explicit user option for self-signed certs
	}
	c := &Client{
		cfg:      cfg,
		baseURL:  parsedBase,
		authMode: cfg.AuthMode(),
	}
	c.httpClient = &http.Client{
		Timeout:       cfg.Timeout,
		Transport:     transport,
		Jar:           jar,
		CheckRedirect: c.newSameOriginRedirectCheck(parsedBase),
	}
	return c, nil
}

func effectivePort(u *url.URL) string {
	if p := u.Port(); p != "" {
		return p
	}
	if strings.EqualFold(u.Scheme, "https") {
		return "443"
	}
	if strings.EqualFold(u.Scheme, "http") {
		return "80"
	}
	return ""
}

func sameOrigin(a, b *url.URL) bool {
	if a == nil || b == nil {
		return false
	}
	return strings.EqualFold(a.Scheme, b.Scheme) &&
		strings.EqualFold(a.Hostname(), b.Hostname()) &&
		effectivePort(a) == effectivePort(b)
}

func (c *Client) newSameOriginRedirectCheck(base *url.URL) func(*http.Request, []*http.Request) error {
	return func(req *http.Request, via []*http.Request) error {
		if len(via) >= maxRedirects {
			return fmt.Errorf("stopped after %d redirects", len(via))
		}
		if !sameOrigin(req.URL, base) {
			req.Header.Del("Authorization")
			req.Header.Del("Cookie")
			req.Header.Del("Token")
			req.Header.Del("Jenkins-Crumb")
			if cf := c.currentCrumbField(); cf != "" {
				req.Header.Del(cf)
			}
			return fmt.Errorf("refusing cross-origin redirect to %s://%s", req.URL.Scheme, req.URL.Host)
		}
		return nil
	}
}

func (c *Client) BaseURL() string {
	return c.cfg.BaseURL
}

func (c *Client) Config() EndpointConfig {
	return c.cfg
}

func (c *Client) recordCookiesLocked(cookies []*http.Cookie) {
	seen := make(map[string]bool, len(c.activeCookieVals))
	for _, existing := range c.activeCookieVals {
		seen[existing] = true
	}
	for _, ck := range cookies {
		if ck == nil {
			continue
		}
		v := strings.TrimSpace(ck.Value)
		if len(v) < 3 || seen[v] {
			continue
		}
		seen[v] = true
		c.activeCookieVals = append(c.activeCookieVals, v)
	}
}

func (c *Client) allSecretsLocked() []string {
	out := c.cfg.Secrets()
	seen := make(map[string]bool, len(out)+len(c.activeCookieVals)+2)
	for _, s := range out {
		seen[s] = true
	}
	add := func(v string) {
		trimmed := strings.TrimSpace(v)
		if len(trimmed) < 3 || seen[trimmed] {
			return
		}
		seen[trimmed] = true
		out = append(out, trimmed)
	}
	for _, v := range c.activeCookieVals {
		add(v)
	}
	if c.crumbValue != "" {
		add(c.crumbValue)
	}
	if c.httpClient != nil && c.httpClient.Jar != nil && c.baseURL != nil {
		for _, ck := range c.httpClient.Jar.Cookies(c.baseURL) {
			if ck != nil {
				add(ck.Value)
			}
		}
	}
	return out
}

// AllSecrets returns configured credentials, derived Basic Auth encodings,
// runtime session cookies, and the active CSRF Crumb for consistent redaction.
func (c *Client) AllSecrets() []string {
	c.authMu.Lock()
	defer c.authMu.Unlock()
	return c.allSecretsLocked()
}

func (c *Client) redact(text string) string {
	return Redact(text, c.AllSecrets()...)
}

func (c *Client) redactTruncate(text string, maxLen int) string {
	return RedactAndTruncate(text, maxLen, c.AllSecrets()...)
}

func (c *Client) redactTruncateLocked(text string, maxLen int) string {
	return RedactAndTruncate(text, maxLen, c.allSecretsLocked()...)
}

func (c *Client) StatusSnapshot() ConnectionStatus {
	c.authMu.Lock()
	defer c.authMu.Unlock()
	return ConnectionStatus{
		BaseURL:        c.cfg.BaseURL,
		Username:       c.cfg.Username,
		AuthMode:       c.authMode,
		JenkinsVersion: c.jenkinsVersion,
		CrumbEnabled:   c.crumbEnabled,
		QuietingDown:   c.quietingDown,
		Connected:      c.connected,
		ConnectedAt:    c.connectedAt,
		LastError:      c.lastErr,
	}
}

func (c *Client) buildURL(path string, query map[string]string) string {
	if !strings.HasPrefix(path, "/") {
		path = "/" + path
	}
	full := c.cfg.BaseURL + path
	if len(query) > 0 {
		q := url.Values{}
		for k, v := range query {
			q.Set(k, v)
		}
		full += "?" + q.Encode()
	}
	return full
}

func (c *Client) doRequest(
	ctx context.Context,
	method, path string,
	query map[string]string,
	body io.Reader,
	contentType string,
	isWrite bool,
) (http.Header, []byte, *APIError) {
	endpoint := c.buildURL(path, query)
	req, err := http.NewRequestWithContext(ctx, method, endpoint, body)
	if err != nil {
		return nil, nil, NewErrorWithDetail(ErrUpstream, "创建请求失败", c.redactTruncate(err.Error(), 200))
	}
	req.Header.Set("Accept", "application/json, text/plain, */*")
	if contentType != "" {
		req.Header.Set("Content-Type", contentType)
	}
	c.applyAuthAndCrumb(req, isWrite)

	resp, doErr := c.httpClient.Do(req)
	if doErr != nil {
		return nil, nil, NewErrorWithDetail(ErrUpstream, "请求 Jenkins 失败", c.redactTruncate(doErr.Error(), 220))
	}
	defer resp.Body.Close()

	if cks := resp.Cookies(); len(cks) > 0 {
		c.authMu.Lock()
		c.recordCookiesLocked(cks)
		c.authMu.Unlock()
	}

	raw, readErr := io.ReadAll(io.LimitReader(resp.Body, maxJSONResponseBytes))
	if readErr != nil {
		return resp.Header, nil, NewErrorWithDetail(ErrUpstream, "读取 Jenkins 响应失败", c.redactTruncate(readErr.Error(), 200))
	}

	if resp.StatusCode == http.StatusUnauthorized {
		return resp.Header, raw, NewStatusError(ErrAuth, resp.StatusCode, c.formatAuthHint(resp.StatusCode), c.redactTruncate(string(raw), 200))
	}
	if resp.StatusCode == http.StatusForbidden {
		return resp.Header, raw, NewStatusError(ErrPermission, resp.StatusCode, c.formatAuthHint(resp.StatusCode), c.redactTruncate(string(raw), 200))
	}
	if resp.StatusCode == http.StatusNotFound {
		return resp.Header, raw, NewStatusError(ErrNotFound, resp.StatusCode, "Jenkins 资源不存在 (HTTP 404)", c.redactTruncate(string(raw), 180))
	}
	if resp.StatusCode >= 400 {
		return resp.Header, raw, NewStatusError(ErrUpstream, resp.StatusCode, fmt.Sprintf("Jenkins 返回 HTTP %d", resp.StatusCode), c.redactTruncate(string(raw), 200))
	}
	return resp.Header, raw, nil
}

// GetJSON executes an authenticated GET and decodes JSON into out.
func (c *Client) GetJSON(ctx context.Context, path string, query map[string]string, out any) (http.Header, *APIError) {
	headers, body, apiErr := c.doRequest(ctx, http.MethodGet, path, query, nil, "", false)
	if apiErr != nil {
		return headers, apiErr
	}
	if out != nil {
		if err := json.Unmarshal(body, out); err != nil {
			return headers, NewErrorWithDetail(ErrUpstream, "解析 Jenkins JSON 响应失败", c.redactTruncate(string(body), 180))
		}
	}
	return headers, nil
}

func (c *Client) postWithCrumbRetry(
	ctx context.Context,
	path string,
	query map[string]string,
	encodedBody string,
	contentType string,
) (http.Header, []byte, *APIError) {
	if c.needsCrumb() && c.currentCrumbField() == "" {
		// Best-effort lazy crumb fetch for session-pool clients that skipped Connect.
		_ = c.RefreshCrumb(ctx)
	}
	var reader io.Reader
	if encodedBody != "" {
		reader = strings.NewReader(encodedBody)
	}
	headers, body, apiErr := c.doRequest(ctx, http.MethodPost, path, query, reader, contentType, true)
	if apiErr != nil && c.needsCrumb() && c.isCrumbError(apiErr.Status, apiErr.Detail) {
		if refreshErr := c.RefreshCrumb(ctx); refreshErr == nil {
			var retryReader io.Reader
			if encodedBody != "" {
				retryReader = strings.NewReader(encodedBody)
			}
			return c.doRequest(ctx, http.MethodPost, path, query, retryReader, contentType, true)
		}
	}
	return headers, body, apiErr
}

// PostForm sends a form-encoded POST request with automatic CSRF Crumb handling.
func (c *Client) PostForm(ctx context.Context, path string, form url.Values) (http.Header, []byte, *APIError) {
	encoded := ""
	if form != nil {
		encoded = form.Encode()
	}
	return c.postWithCrumbRetry(ctx, path, nil, encoded, "application/x-www-form-urlencoded; charset=UTF-8")
}

// PostEmpty sends a bodyless POST request (with optional query params) and automatic Crumb handling.
func (c *Client) PostEmpty(ctx context.Context, path string, query map[string]string) (http.Header, []byte, *APIError) {
	return c.postWithCrumbRetry(ctx, path, query, "", "")
}

// PostBuild triggers /build or /buildWithParameters and parses the Location header
// to return the queued item ID (0 if the controller returned no queue Location).
func (c *Client) PostBuild(ctx context.Context, path string, form url.Values) (int64, string, *APIError) {
	headers, _, apiErr := c.PostForm(ctx, path, form)
	if apiErr != nil {
		return 0, "", apiErr
	}
	loc := strings.TrimSpace(headers.Get("Location"))
	if loc == "" {
		return 0, "", nil
	}
	var queueURL string
	if parsed, err := url.Parse(loc); err == nil {
		if parsed.IsAbs() {
			if sameOrigin(parsed, c.baseURL) {
				queueURL = parsed.String()
			}
		} else if c.baseURL != nil {
			resolved := c.baseURL.ResolveReference(parsed)
			if sameOrigin(resolved, c.baseURL) {
				queueURL = resolved.String()
			}
		}
	}
	var queueID int64
	if m := queueIDRe.FindStringSubmatch(loc); len(m) == 2 {
		if n, err := strconv.ParseInt(m[1], 10, 64); err == nil {
			queueID = n
		}
	}
	return queueID, queueURL, nil
}

// GetProgressiveText fetches an incremental console log slice from Jenkins
// progressiveText endpoint, parsing X-Text-Size and X-More-Data headers.
func (c *Client) GetProgressiveText(ctx context.Context, path string, start int64, maxBytes int) (*ProgressiveLogChunk, *APIError) {
	if start < 0 {
		start = 0
	}
	if maxBytes <= 0 {
		maxBytes = defaultLogChunkBytes
	}
	if maxBytes > maxLogChunkBytes {
		maxBytes = maxLogChunkBytes
	}

	endpoint := c.buildURL(path, map[string]string{"start": strconv.FormatInt(start, 10)})
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, endpoint, nil)
	if err != nil {
		return nil, NewErrorWithDetail(ErrUpstream, "创建日志请求失败", c.redactTruncate(err.Error(), 200))
	}
	req.Header.Set("Accept", "text/plain, */*")
	c.applyAuthAndCrumb(req, false)

	resp, doErr := c.httpClient.Do(req)
	if doErr != nil {
		return nil, NewErrorWithDetail(ErrUpstream, "拉取控制台日志失败", c.redactTruncate(doErr.Error(), 220))
	}
	defer resp.Body.Close()

	if resp.StatusCode == http.StatusUnauthorized {
		raw, _ := io.ReadAll(io.LimitReader(resp.Body, 4096))
		return nil, NewStatusError(ErrAuth, resp.StatusCode, c.formatAuthHint(resp.StatusCode), c.redactTruncate(string(raw), 200))
	}
	if resp.StatusCode == http.StatusForbidden {
		raw, _ := io.ReadAll(io.LimitReader(resp.Body, 4096))
		return nil, NewStatusError(ErrPermission, resp.StatusCode, c.formatAuthHint(resp.StatusCode), c.redactTruncate(string(raw), 200))
	}
	if resp.StatusCode == http.StatusNotFound {
		return nil, NewStatusError(ErrNotFound, resp.StatusCode, "构建日志不存在 (HTTP 404)", "")
	}
	if resp.StatusCode >= 400 {
		raw, _ := io.ReadAll(io.LimitReader(resp.Body, 4096))
		return nil, NewStatusError(ErrUpstream, resp.StatusCode, fmt.Sprintf("拉取日志返回 HTTP %d", resp.StatusCode), c.redactTruncate(string(raw), 200))
	}

	raw, readErr := io.ReadAll(io.LimitReader(resp.Body, int64(maxBytes)+1))
	if readErr != nil {
		return nil, NewErrorWithDetail(ErrUpstream, "读取日志内容失败", c.redactTruncate(readErr.Error(), 200))
	}
	truncated := false
	if len(raw) > maxBytes {
		raw = raw[:maxBytes]
		truncated = true
	}

	text := c.redact(string(raw))
	nextStart := start + int64(len(raw))
	if sizeHdr := strings.TrimSpace(resp.Header.Get("X-Text-Size")); sizeHdr != "" {
		if n, parseErr := strconv.ParseInt(sizeHdr, 10, 64); parseErr == nil && n >= start {
			if truncated {
				nextStart = start + int64(len(raw))
			} else {
				nextStart = n
			}
		}
	}
	hasMore := strings.EqualFold(strings.TrimSpace(resp.Header.Get("X-More-Data")), "true") || truncated

	return &ProgressiveLogChunk{
		Text:      text,
		Start:     start,
		NextStart: nextStart,
		HasMore:   hasMore,
		Truncated: truncated,
	}, nil
}
