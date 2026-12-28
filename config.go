package main

import (
	"fmt"
	"net/url"
	"os"
)

const (
	upstreamURLEnv = "UPSTREAM_URL"
	apiKeyEnv      = "PLANETAPI_API_KEY"
	apiKeyHeader   = "X-API-Key"
	listenAddrEnv  = "LISTEN_ADDR"
)

type config struct {
	listenAddr string
	upstream   *url.URL
	apiKey     string
}

func loadConfig() (config, error) {
	upstreamRaw := os.Getenv(upstreamURLEnv)
	upstream, err := url.Parse(upstreamRaw)
	if err != nil || upstreamRaw == "" || upstream.Host == "" ||
		upstream.Hostname() == "" ||
		(upstream.Scheme != "http" && upstream.Scheme != "https") ||
		upstream.User != nil || upstream.Fragment != "" {
		return config{}, fmt.Errorf("%s must be an absolute http or https URL without user info or a fragment", upstreamURLEnv)
	}

	apiKey := os.Getenv(apiKeyEnv)
	if apiKey == "" {
		return config{}, fmt.Errorf("%s must be set", apiKeyEnv)
	}
	// Rejects ASCII control characters which aren’t appropriate in an HTTP header value.
	for _, r := range apiKey {
		if (r < 0x20 && r != '\t') || r == 0x7f {
			return config{}, fmt.Errorf("%s contains an invalid HTTP header character", apiKeyEnv)
		}
	}

	listenAddr := os.Getenv(listenAddrEnv)
	if listenAddr == "" {
		listenAddr = ":8081"
	}

	return config{
		listenAddr: listenAddr,
		upstream:   upstream,
		apiKey:     apiKey,
	}, nil
}
