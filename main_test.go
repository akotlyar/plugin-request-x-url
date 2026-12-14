package plugin_request_x_url

import (
	"context"
	"net/http"
	"net/http/httptest"
	"testing"
)

const logForwardedForHeader = "X-Log-Forwarded-For"

func enabledConfig() *Config {
	cfg := CreateConfig()
	cfg.LogForwardedForHeaderName = logForwardedForHeader
	return cfg
}

func TestLogForwardedFor(t *testing.T) {
	tests := []struct {
		name       string
		remoteAddr string
		incoming   []string
		want       string
	}{
		{name: "direct client", remoteAddr: "192.0.2.10:1234", want: "192.0.2.10"},
		{name: "proxy chain", remoteAddr: "192.0.2.10:1234", incoming: []string{"203.0.113.1", "198.51.100.2"}, want: "203.0.113.1, 198.51.100.2, 192.0.2.10"},
		{name: "ipv6", remoteAddr: "[2001:db8::1]:1234", want: "2001:db8::1"},
		{name: "invalid remote address", remoteAddr: "invalid", incoming: []string{"203.0.113.1"}, want: "203.0.113.1"},
		{name: "no usable address", remoteAddr: "invalid"},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			req := httptest.NewRequest(http.MethodGet, "http://example.com/path?q=1", nil)
			req.RemoteAddr = tt.remoteAddr
			for _, v := range tt.incoming {
				req.Header.Add("X-Forwarded-For", v)
			}
			req.Header.Set(logForwardedForHeader, "untrusted input")
			next := http.HandlerFunc(func(_ http.ResponseWriter, r *http.Request) {
				if got := r.Header.Get(logForwardedForHeader); got != tt.want {
					t.Errorf("logging header = %q, want %q", got, tt.want)
				}
				if got := r.Header.Values("X-Forwarded-For"); len(got) != len(tt.incoming) {
					t.Errorf("X-Forwarded-For was changed: %v", got)
				} else {
					for i := range got {
						if got[i] != tt.incoming[i] {
							t.Errorf("X-Forwarded-For was changed: %v", got)
						}
					}
				}
				if got := r.Header.Get(defaultHeader); got != "http://example.com/path?q=1" {
					t.Errorf("URL header = %q", got)
				}
			})
			handler, err := New(context.Background(), next, enabledConfig(), "test")
			if err != nil {
				t.Fatal(err)
			}
			handler.ServeHTTP(httptest.NewRecorder(), req)
		})
	}
}

func TestRealIPFromForwardedFor(t *testing.T) {
	tests := []struct {
		name string
		xff  []string
		want string
	}{
		{name: "single address", xff: []string{" 128.0.245.185 "}, want: "128.0.245.185"},
		{name: "ipv6", xff: []string{"2001:db8::1"}, want: "2001:db8::1"},
		{name: "no header", want: "20.240.179.3"},
		{name: "chain", xff: []string{"128.0.245.185, 192.0.2.1"}, want: "20.240.179.3"},
		{name: "multiple headers", xff: []string{"128.0.245.185", "192.0.2.1"}, want: "20.240.179.3"},
		{name: "invalid address", xff: []string{"not-an-ip"}, want: "20.240.179.3"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			req := httptest.NewRequest(http.MethodGet, "http://example.com/", nil)
			req.Header.Set("X-Real-Ip", "20.240.179.3")
			for _, v := range tt.xff {
				req.Header.Add("X-Forwarded-For", v)
			}
			next := http.HandlerFunc(func(_ http.ResponseWriter, r *http.Request) {
				if got := r.Header.Get("X-Real-Ip"); got != tt.want {
					t.Errorf("X-Real-Ip = %q, want %q", got, tt.want)
				}
			})
			handler, err := New(context.Background(), next, enabledConfig(), "test")
			if err != nil {
				t.Fatal(err)
			}
			handler.ServeHTTP(httptest.NewRecorder(), req)
		})
	}
}

func TestIPHandlingIsDisabledByDefault(t *testing.T) {
	req := httptest.NewRequest(http.MethodGet, "http://example.com/", nil)
	req.Header.Set("X-Forwarded-For", "128.0.245.185")
	req.Header.Set("X-Real-Ip", "20.240.179.3")
	next := http.HandlerFunc(func(_ http.ResponseWriter, r *http.Request) {
		if got := r.Header.Get("X-Real-Ip"); got != "20.240.179.3" {
			t.Errorf("unexpected X-Real-Ip: %q", got)
		}
		if got := r.Header.Get(logForwardedForHeader); got != "" {
			t.Errorf("unexpected log header: %q", got)
		}
		if got := r.Header.Get(defaultHeader); got != "http://example.com/" {
			t.Errorf("URL header = %q", got)
		}
	})
	handler, err := New(context.Background(), next, CreateConfig(), "test")
	if err != nil {
		t.Fatal(err)
	}
	handler.ServeHTTP(httptest.NewRecorder(), req)
}

func TestLogHeaderCannotOverwriteOtherHeaders(t *testing.T) {
	for _, header := range []string{defaultHeader, "x-forwarded-for", "X-Real-IP"} {
		cfg := CreateConfig()
		cfg.LogForwardedForHeaderName = header
		if _, err := New(context.Background(), http.NotFoundHandler(), cfg, "test"); err == nil {
			t.Errorf("expected error for header %q", header)
		}
	}
}
