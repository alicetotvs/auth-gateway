package main

import (
	"io"
	"net/http"
	"net/http/httptest"
	"net/url"
	"strings"
	"testing"
)

func TestProxyForwardsRequestAndInjectsAPIKey(t *testing.T) {
	const secret = "gateway-secret"

	upstream := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if got := r.Header.Values(apiKeyHeader); len(got) != 1 || got[0] != secret {
			t.Errorf("upstream %s values = %q, want exactly [%q]", apiKeyHeader, got, secret)
		}
		if r.Method != http.MethodPost {
			t.Errorf("upstream method = %q, want POST", r.Method)
		}
		if r.URL.Path != "/api/v1/items" || r.URL.RawQuery != "page=2&sort=name" {
			t.Errorf("upstream URL = %q, want path and query preserved", r.URL.String())
		}
		body, err := io.ReadAll(r.Body)
		if err != nil {
			t.Errorf("read upstream request body: %v", err)
		}
		if string(body) != "request-body" {
			t.Errorf("upstream body = %q, want request-body", body)
		}
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusCreated)
		_, _ = io.WriteString(w, `{"created":true}`)
	}))
	defer upstream.Close()

	target, err := url.Parse(upstream.URL)
	if err != nil {
		t.Fatal(err)
	}
	gateway := httptest.NewServer(newProxy(config{upstream: target, apiKey: secret}))
	defer gateway.Close()

	req, err := http.NewRequest(http.MethodPost, gateway.URL+"/api/v1/items?page=2&sort=name", strings.NewReader("request-body"))
	if err != nil {
		t.Fatal(err)
	}
	req.Header.Add(apiKeyHeader, "client-supplied-key")
	req.Header.Add(apiKeyHeader, "second-client-key")

	res, err := http.DefaultClient.Do(req)
	if err != nil {
		t.Fatal(err)
	}
	defer res.Body.Close()
	responseBody, err := io.ReadAll(res.Body)
	if err != nil {
		t.Fatal(err)
	}
	if res.StatusCode != http.StatusCreated {
		t.Errorf("response status = %d, want %d", res.StatusCode, http.StatusCreated)
	}
	if res.Header.Get("Content-Type") != "application/json" {
		t.Errorf("response Content-Type = %q, want application/json", res.Header.Get("Content-Type"))
	}
	if string(responseBody) != `{"created":true}` {
		t.Errorf("response body = %q, want response body relayed", responseBody)
	}
}

func TestLoadConfigValidation(t *testing.T) {
	tests := []struct {
		name        string
		upstreamURL string
		apiKey      string
	}{
		{name: "missing upstream", apiKey: "secret"},
		{name: "invalid upstream scheme", upstreamURL: "ftp://internal.example", apiKey: "secret"},
		{name: "missing upstream host", upstreamURL: "http://", apiKey: "secret"},
		{name: "empty upstream hostname", upstreamURL: "http://:8080", apiKey: "secret"},
		{name: "missing API key", upstreamURL: "http://internal.example"},
		{name: "API key contains newline", upstreamURL: "http://internal.example", apiKey: "secret\nforged: value"},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Setenv(upstreamURLEnv, tt.upstreamURL)
			t.Setenv(apiKeyEnv, tt.apiKey)
			t.Setenv(listenAddrEnv, "")
			if _, err := loadConfig(); err == nil {
				t.Fatal("loadConfig() succeeded, want validation error")
			}
		})
	}
}

func TestLoadConfigDefaultsListenAddress(t *testing.T) {
	t.Setenv(upstreamURLEnv, "http://internal.example")
	t.Setenv(apiKeyEnv, "secret")
	t.Setenv(listenAddrEnv, "")

	cfg, err := loadConfig()
	if err != nil {
		t.Fatal(err)
	}
	if cfg.listenAddr != ":8081" {
		t.Errorf("listen address = %q, want :8081", cfg.listenAddr)
	}
	if cfg.upstream.String() != "http://internal.example" {
		t.Errorf("upstream = %q, want http://internal.example", cfg.upstream)
	}
}

func TestProxyReturnsBadGatewayWhenUpstreamIsUnavailable(t *testing.T) {
	upstream := httptest.NewServer(http.HandlerFunc(func(http.ResponseWriter, *http.Request) {}))
	target, err := url.Parse(upstream.URL)
	if err != nil {
		t.Fatal(err)
	}
	upstream.Close()

	gateway := httptest.NewServer(newProxy(config{upstream: target, apiKey: "secret"}))
	defer gateway.Close()

	res, err := http.Get(gateway.URL)
	if err != nil {
		t.Fatal(err)
	}
	defer res.Body.Close()
	if res.StatusCode != http.StatusBadGateway {
		t.Errorf("response status = %d, want %d", res.StatusCode, http.StatusBadGateway)
	}
}
