// Package proxyhaturl builds ProxyHat gateway proxy URLs for ProjectDiscovery's
// recon CLIs — katana, httpx, and subfinder — which each accept a single proxy
// flag (katana/subfinder: -proxy, httpx: -http-proxy). Feed the URL straight in:
//
//	katana    -u https://example.com -proxy      "$(projectdiscovery-proxyhat url -country us)"
//	httpx     -l hosts.txt           -http-proxy "$(projectdiscovery-proxyhat url -country de -sticky)"
//	subfinder -d example.com         -proxy      "$(projectdiscovery-proxyhat url -country gb)"
//
// It resolves a sub-user's gateway credentials (explicitly, from the
// environment, or by auto-selecting an active sub-user with an API key), encodes
// the geo/session targeting into the proxy username using ProxyHat's grammar,
// and returns a ready-to-use gateway URL:
//
//	u, err := proxyhaturl.URL(proxyhaturl.Country("us"))
//	// http://<user>-country-us:<pass>@gate.proxyhat.com:8080
//
// By default the username is stable, so the gateway rotates the exit IP per
// connection. Add Sticky (or StickyTTL) to pin one residential IP.
package proxyhaturl

import "context"

// URL resolves credentials and targeting into a ProxyHat gateway proxy URL,
// suitable for a ProjectDiscovery CLI's -proxy/-http-proxy flag. It performs a
// network call only when credentials must be auto-selected from an API key (see
// APIKey); with explicit Username/Password or the matching environment
// variables it is fully offline.
func URL(opts ...Option) (string, error) {
	return URLContext(context.Background(), opts...)
}

// URLContext is URL with a caller-supplied context governing the optional
// API-key sub-user lookup.
func URLContext(ctx context.Context, opts ...Option) (string, error) {
	cfg := &config{}
	for _, opt := range opts {
		opt(cfg)
	}

	if err := validateTargeting(cfg); err != nil {
		return "", err
	}

	creds, err := resolveCredentials(ctx, cfg)
	if err != nil {
		return "", err
	}

	if cfg.sticky {
		sid, err := randomHex(8)
		if err != nil {
			return "", err
		}
		cfg.sid = sid
	}

	return buildConnectionURL(cfg, creds).String(), nil
}
