package plugin_request_x_url

import (
	"context"
	"fmt"
	"net"
	"net/http"
	"strings"
)

const defaultHeader = "X-Request-Url"

type Config struct {
	HeaderName                string
	LogForwardedForHeaderName string
}

func CreateConfig() *Config {
	return &Config{
		HeaderName: defaultHeader,
	}
}

func New(ctx context.Context, next http.Handler, config *Config, _ string) (http.Handler, error) {
	logHeader := config.LogForwardedForHeaderName
	if logHeader != "" && (strings.EqualFold(logHeader, config.HeaderName) || strings.EqualFold(logHeader, "X-Forwarded-For") || strings.EqualFold(logHeader, "X-Real-Ip")) {
		return nil, fmt.Errorf("logForwardedForHeaderName must be distinct from the URL, X-Forwarded-For and X-Real-Ip headers")
	}
	return http.HandlerFunc(func(rw http.ResponseWriter, r *http.Request) {
		// --- scheme ---
		scheme := firstHeaderValue(r.Header, "X-Forwarded-Proto")
		if scheme == "" {
			if r.TLS != nil {
				scheme = "https"
			} else {
				scheme = "http"
			}
		}

		// --- host ---
		host := firstHeaderValue(r.Header, "X-Forwarded-Host")
		if host == "" {
			host = r.Host
		}

		// --- path + query ---
		uri := r.URL.RequestURI() // includes query string

		fullURL := scheme + "://" + host + uri

		// set (not add) чтобы не накапливались дубли при повторных проксях
		r.Header.Set(config.HeaderName, fullURL)

		if logHeader != "" {
			// Only use an unambiguous single address. Selecting an address from a
			// proxy chain requires knowing how each trusted proxy builds that chain.
			xffValues := r.Header.Values("X-Forwarded-For")
			if len(xffValues) == 1 {
				clientIP := strings.TrimSpace(xffValues[0])
				if net.ParseIP(clientIP) != nil {
					r.Header.Set("X-Real-Ip", clientIP)
				}
			}

			// Build a separate logging field without changing the forwarded header:
			// the reverse proxy appends RemoteAddr to X-Forwarded-For later.
			forwardedFor := strings.Join(r.Header.Values("X-Forwarded-For"), ", ")
			if clientIP, _, err := net.SplitHostPort(r.RemoteAddr); err == nil {
				if forwardedFor != "" {
					forwardedFor += ", "
				}
				forwardedFor += clientIP
			}
			if forwardedFor == "" {
				r.Header.Del(logHeader)
			} else {
				r.Header.Set(logHeader, forwardedFor)
			}
		}

		next.ServeHTTP(rw, r)
	}), nil
}

func firstHeaderValue(h http.Header, key string) string {
	v := strings.TrimSpace(h.Get(key))
	if v == "" {
		return ""
	}
	// на всякий случай режем "https, http" или "a,b"
	if i := strings.IndexByte(v, ','); i >= 0 {
		v = v[:i]
	}
	return strings.TrimSpace(v)
}
