package jenkins

import (
	"crypto/sha256"
	"encoding/base64"
	"encoding/hex"
	"fmt"
	"net"
	"net/url"
	"strconv"
	"strings"
	"time"
)

const (
	DefaultTimeoutSecs = 15
	MinTimeoutSecs     = 5
	MaxTimeoutSecs     = 120
)

// EndpointConfig holds resolved connection and authentication settings for one
// Jenkins Controller instance. Secret fields must never be logged or sent to UI.
type EndpointConfig struct {
	BaseURL       string
	Username      string
	APIToken      string
	Password      string
	SessionCookie string
	Timeout       time.Duration
	InsecureTLS   bool
}

// AuthMode returns the resolved authentication precedence:
// api_token > password > cookie > anonymous.
func (c EndpointConfig) AuthMode() string {
	if c.Username != "" && c.APIToken != "" {
		return "api_token"
	}
	if c.Username != "" && c.Password != "" {
		return "password"
	}
	if c.SessionCookie != "" {
		return "cookie"
	}
	return "anonymous"
}

// Secrets returns all sensitive values for redaction, including derived Basic
// Auth Base64 credentials and individual cookie values.
func (c EndpointConfig) Secrets() []string {
	out := make([]string, 0, 6)
	add := func(v string) {
		trimmed := strings.TrimSpace(v)
		if len(trimmed) >= 3 {
			out = append(out, trimmed)
		}
	}
	add(c.APIToken)
	add(c.Password)
	if c.Username != "" && c.APIToken != "" {
		add(base64.StdEncoding.EncodeToString([]byte(c.Username + ":" + c.APIToken)))
	}
	if c.Username != "" && c.Password != "" {
		add(base64.StdEncoding.EncodeToString([]byte(c.Username + ":" + c.Password)))
	}
	if c.SessionCookie != "" {
		add(c.SessionCookie)
		for _, part := range strings.Split(c.SessionCookie, ";") {
			if _, val, ok := strings.Cut(part, "="); ok {
				v := strings.TrimSpace(val)
				if len(v) >= 6 {
					add(v)
				}
			}
		}
	}
	return out
}

// Fingerprint returns a non-reversible SHA-256 digest identifying this exact
// connection configuration for MCP session pooling.
func (c EndpointConfig) Fingerprint() string {
	h := sha256.New()
	_, _ = fmt.Fprintf(h, "%s|%s|%s|%s|%s|%t|%d",
		c.BaseURL,
		c.Username,
		c.APIToken,
		c.Password,
		c.SessionCookie,
		c.InsecureTLS,
		int(c.Timeout.Seconds()),
	)
	return hex.EncodeToString(h.Sum(nil))
}

var knownJenkinsSuffixes = []string{
	"/job",
	"/view",
	"/login",
	"/loginError",
	"/manage",
	"/computer",
	"/queue",
	"/api/json",
	"/api",
	"/crumbIssuer",
	"/blue",
}

// BuildBaseURL normalizes scheme, host (including pasted full URLs), port, and
// context path into a clean Jenkins base URL without a trailing slash.
// Empty scheme defaults to "https" (port 443).
func BuildBaseURL(scheme, rawHost string, port int, contextPath string) (string, *APIError) {
	host := strings.TrimSpace(rawHost)
	if host == "" {
		return "", NewError(ErrInvalidParams, "主机地址不能为空")
	}

	normScheme := strings.ToLower(strings.TrimSpace(scheme))
	if normScheme == "" {
		normScheme = "https"
	}

	normPath := strings.TrimSpace(contextPath)

	// Allow users to paste a full Jenkins URL into the Host field.
	if strings.Contains(host, "://") {
		parsed, err := url.Parse(host)
		if err != nil || parsed.Host == "" {
			return "", NewError(ErrInvalidParams, "Jenkins URL 格式无效")
		}
		if parsed.Scheme != "http" && parsed.Scheme != "https" {
			return "", NewError(ErrInvalidParams, "仅支持 http 或 https 协议")
		}
		normScheme = parsed.Scheme
		host = parsed.Hostname()
		if p := parsed.Port(); p != "" {
			if n, err := strconv.Atoi(p); err == nil && n > 0 && n <= 65535 {
				port = n
			}
		} else if normScheme == "https" {
			port = 443
		} else {
			port = 80
		}
		parsedPath := stripKnownJenkinsSuffix(strings.TrimSpace(parsed.Path))
		if parsedPath != "" {
			normPath = parsedPath
		}
	} else {
		host = strings.TrimRight(host, "/")
		if h, p, err := net.SplitHostPort(host); err == nil && h != "" {
			host = h
			if n, err := strconv.Atoi(p); err == nil && n > 0 && n <= 65535 {
				port = n
			}
		}
	}

	if normScheme != "http" && normScheme != "https" {
		return "", NewError(ErrInvalidParams, "仅支持 http 或 https 协议")
	}
	if port <= 0 || port > 65535 {
		if normScheme == "https" {
			port = 443
		} else {
			port = 80
		}
	}

	normPath = normalizeContextPath(normPath)
	hostPort := host
	if (normScheme == "http" && port != 80) || (normScheme == "https" && port != 443) {
		hostPort = net.JoinHostPort(host, strconv.Itoa(port))
	} else if strings.Contains(host, ":") && !strings.HasPrefix(host, "[") {
		hostPort = "[" + host + "]"
	}

	return normScheme + "://" + hostPort + normPath, nil
}

func normalizeContextPath(p string) string {
	p = strings.TrimSpace(p)
	if p == "" || p == "/" {
		return ""
	}
	if !strings.HasPrefix(p, "/") {
		p = "/" + p
	}
	p = strings.TrimRight(p, "/")
	return p
}

func stripKnownJenkinsSuffix(p string) string {
	p = strings.TrimRight(p, "/")
	lower := strings.ToLower(p)
	best := len(p)
	for _, suffix := range knownJenkinsSuffixes {
		idx := strings.Index(lower, strings.ToLower(suffix))
		if idx < 0 {
			continue
		}
		// Require segment boundary before and after suffix.
		if idx > 0 && p[idx-1] != '/' && !strings.HasPrefix(suffix, "/") {
			continue
		}
		after := idx + len(suffix)
		if after == len(p) || p[after] == '/' || p[after] == '?' {
			if idx < best {
				best = idx
			}
		}
	}
	if best < len(p) {
		return strings.TrimRight(p[:best], "/")
	}
	return p
}

// EncodeJobPath safely encodes a Jenkins job full name (including nested CloudBees
// Folder / Multibranch names like "prod/backend/order-api") into
// "/job/prod/job/backend/job/order-api". Rejects path traversal and control chars.
func EncodeJobPath(fullName string) (string, *APIError) {
	cleaned := strings.TrimSpace(fullName)
	if cleaned == "" {
		return "", NewError(ErrInvalidParams, "任务名称不能为空")
	}
	if hasControlChar(cleaned) {
		return "", NewError(ErrInvalidParams, "任务名称包含非法控制字符")
	}
	if strings.Contains(cleaned, "\\") {
		return "", NewError(ErrInvalidParams, "任务名称不能包含反斜杠")
	}
	cleaned = strings.Trim(cleaned, "/")
	if cleaned == "" {
		return "", NewError(ErrInvalidParams, "任务名称不能为空")
	}

	rawSegs := strings.Split(cleaned, "/")
	// Support callers that accidentally pass "/job/a/job/b" by unwrapping repeated "job" prefixes
	// only when alternating strictly.
	segs := make([]string, 0, len(rawSegs))
	if len(rawSegs) >= 2 && rawSegs[0] == "job" {
		alternating := true
		for i, s := range rawSegs {
			if i%2 == 0 && s != "job" {
				alternating = false
				break
			}
			if i%2 == 1 && s == "" {
				alternating = false
				break
			}
		}
		if alternating && len(rawSegs)%2 == 0 {
			for i := 1; i < len(rawSegs); i += 2 {
				segs = append(segs, rawSegs[i])
			}
		} else {
			segs = rawSegs
		}
	} else {
		segs = rawSegs
	}

	if len(segs) == 0 {
		return "", NewError(ErrInvalidParams, "任务名称不能为空")
	}

	var b strings.Builder
	for _, seg := range segs {
		s := strings.TrimSpace(seg)
		if s == "" || s == "." || s == ".." {
			return "", NewError(ErrInvalidParams, "任务路径包含非法片段："+seg)
		}
		if unescaped, err := url.PathUnescape(s); err == nil {
			if unescaped == "." || unescaped == ".." || strings.Contains(unescaped, "/") || strings.Contains(unescaped, "\\") || hasControlChar(unescaped) {
				return "", NewError(ErrInvalidParams, "任务路径包含非法编码片段")
			}
			s = unescaped
		}
		b.WriteString("/job/")
		b.WriteString(url.PathEscape(s))
	}
	return b.String(), nil
}

func hasControlChar(s string) bool {
	for _, r := range s {
		if r < 0x20 || r == 0x7f {
			return true
		}
	}
	return false
}

// ClampTimeout enforces safe HTTP timeout bounds.
func ClampTimeout(secs int) time.Duration {
	if secs <= 0 {
		secs = DefaultTimeoutSecs
	}
	if secs < MinTimeoutSecs {
		secs = MinTimeoutSecs
	}
	if secs > MaxTimeoutSecs {
		secs = MaxTimeoutSecs
	}
	return time.Duration(secs) * time.Second
}

// ContextPathLabel formats a normalized context path for display/form fill.
func ContextPathLabel(baseURL string) string {
	parsed, err := url.Parse(baseURL)
	if err != nil {
		return "/"
	}
	if parsed.Path == "" {
		return "/"
	}
	return parsed.Path
}
