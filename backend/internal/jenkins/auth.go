package jenkins

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"strings"
	"time"
)

type crumbResponse struct {
	CrumbRequestField string `json:"crumbRequestField"`
	Crumb             string `json:"crumb"`
}

// Connect seeds any configured session cookie, verifies connectivity against
// /api/json (capturing X-Jenkins version), and fetches the CSRF Crumb when
// authenticating via password or session cookie.
func (c *Client) Connect(ctx context.Context) (ConnectionStatus, *APIError) {
	c.seedConfiguredCookie()
	mode := c.cfg.AuthMode()

	c.authMu.Lock()
	c.authMode = mode
	c.authMu.Unlock()

	info, apiErr := c.probeController(ctx)
	if apiErr != nil {
		c.authMu.Lock()
		c.connected = false
		c.lastErr = c.redactTruncateLocked(apiErr.Error(), 240)
		c.authMu.Unlock()
		return c.StatusSnapshot(), NewStatusError(apiErr.Code, apiErr.Status, apiErr.Message, c.redactTruncate(apiErr.Detail, 240))
	}

	crumbEnabled := false
	if mode == "password" || mode == "cookie" {
		if err := c.RefreshCrumb(ctx); err != nil {
			// 404 means CSRF protection is disabled; 403/other is recorded non-fatally for read-only access
			if err.Status != http.StatusNotFound {
				c.authMu.Lock()
				c.crumbEnabled = false
				c.lastErr = ""
				c.authMu.Unlock()
			}
		} else {
			c.authMu.Lock()
			crumbEnabled = c.crumbValue != ""
			c.authMu.Unlock()
		}
	}

	c.authMu.Lock()
	c.connected = true
	c.connectedAt = time.Now().Format(time.RFC3339)
	c.jenkinsVersion = info.JenkinsVersion
	c.quietingDown = info.QuietingDown
	if mode == "api_token" {
		c.crumbEnabled = false
	} else {
		c.crumbEnabled = crumbEnabled
	}
	c.lastErr = ""
	c.authMu.Unlock()

	return c.StatusSnapshot(), nil
}

func (c *Client) seedConfiguredCookie() {
	raw := strings.TrimSpace(c.cfg.SessionCookie)
	if raw == "" || c.httpClient == nil || c.httpClient.Jar == nil || c.baseURL == nil {
		return
	}
	cookies := make([]*http.Cookie, 0, 4)
	for _, part := range strings.Split(raw, ";") {
		p := strings.TrimSpace(part)
		if p == "" {
			continue
		}
		name, val, ok := strings.Cut(p, "=")
		if !ok {
			continue
		}
		name = strings.TrimSpace(name)
		val = strings.TrimSpace(val)
		if name == "" || val == "" {
			continue
		}
		cookies = append(cookies, &http.Cookie{
			Name:  name,
			Value: val,
			Path:  "/",
		})
	}
	if len(cookies) > 0 {
		c.httpClient.Jar.SetCookies(c.baseURL, cookies)
		c.authMu.Lock()
		c.recordCookiesLocked(cookies)
		c.authMu.Unlock()
	}
}

func (c *Client) probeController(ctx context.Context) (ControllerInfo, *APIError) {
	var info ControllerInfo
	headers, body, apiErr := c.doRequest(ctx, http.MethodGet, "/api/json", map[string]string{
		"tree": "mode,nodeDescription,quietingDown,useSecurity,numExecutors",
	}, nil, "", false)
	if apiErr != nil {
		return info, apiErr
	}
	if err := json.Unmarshal(body, &info); err != nil {
		return info, NewErrorWithDetail(ErrUpstream, "解析 Jenkins /api/json 响应失败", c.redactTruncate(string(body), 180))
	}
	info.JenkinsVersion = strings.TrimSpace(headers.Get("X-Jenkins"))
	return info, nil
}

// RefreshCrumb fetches /crumbIssuer/api/json and caches the crumb field & value.
// Returns an APIError with Status=404 if CSRF protection is disabled.
func (c *Client) RefreshCrumb(ctx context.Context) *APIError {
	if c.cfg.AuthMode() == "api_token" {
		return nil
	}
	_, body, apiErr := c.doRequest(ctx, http.MethodGet, "/crumbIssuer/api/json", nil, nil, "", false)
	if apiErr != nil {
		if apiErr.Status == http.StatusNotFound {
			c.authMu.Lock()
			c.crumbField = ""
			c.crumbValue = ""
			c.crumbEnabled = false
			c.authMu.Unlock()
		}
		return apiErr
	}
	var cr crumbResponse
	if err := json.Unmarshal(body, &cr); err != nil {
		return NewErrorWithDetail(ErrUpstream, "解析 CSRF Crumb 响应失败", c.redactTruncate(string(body), 180))
	}
	field := strings.TrimSpace(cr.CrumbRequestField)
	val := strings.TrimSpace(cr.Crumb)
	if field == "" || val == "" {
		return NewError(ErrUpstream, "Jenkins 返回了空的 CSRF Crumb")
	}
	c.authMu.Lock()
	c.crumbField = field
	c.crumbValue = val
	c.crumbEnabled = true
	c.authMu.Unlock()
	return nil
}

func (c *Client) currentCrumb() (field, val string) {
	c.authMu.Lock()
	defer c.authMu.Unlock()
	return c.crumbField, c.crumbValue
}

func (c *Client) currentCrumbField() string {
	c.authMu.Lock()
	defer c.authMu.Unlock()
	return c.crumbField
}

func (c *Client) needsCrumb() bool {
	return c.cfg.AuthMode() != "api_token"
}

func (c *Client) applyAuthAndCrumb(req *http.Request, isWrite bool) {
	mode := c.cfg.AuthMode()
	if mode == "api_token" {
		req.SetBasicAuth(c.cfg.Username, c.cfg.APIToken)
	} else if mode == "password" {
		req.SetBasicAuth(c.cfg.Username, c.cfg.Password)
	}
	if isWrite && c.needsCrumb() {
		field, val := c.currentCrumb()
		if field != "" && val != "" {
			req.Header.Set(field, val)
		}
	}
}

func (c *Client) isCrumbError(status int, detail string) bool {
	if status != http.StatusForbidden {
		return false
	}
	lower := strings.ToLower(detail)
	return strings.Contains(lower, "crumb")
}

// ProbeVersion updates cached version/quietingDown metadata from a fresh controller query.
func (c *Client) ProbeController(ctx context.Context) (ControllerInfo, *APIError) {
	info, err := c.probeController(ctx)
	if err != nil {
		return info, err
	}
	c.authMu.Lock()
	if info.JenkinsVersion != "" {
		c.jenkinsVersion = info.JenkinsVersion
	}
	c.quietingDown = info.QuietingDown
	c.authMu.Unlock()
	return info, nil
}

func (c *Client) formatAuthHint(status int) string {
	switch status {
	case http.StatusUnauthorized:
		return fmt.Sprintf("Jenkins 认证失败（HTTP %d），请检查用户名与 API Token / 密码", status)
	case http.StatusForbidden:
		return fmt.Sprintf("Jenkins 拒绝访问（HTTP %d），请检查账号权限或 CSRF Crumb 配置", status)
	default:
		return fmt.Sprintf("Jenkins 返回 HTTP %d", status)
	}
}
