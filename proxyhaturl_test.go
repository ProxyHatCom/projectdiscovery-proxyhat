package proxyhaturl

import (
	"context"
	"net/http"
	"net/http/httptest"
	"net/url"
	"strings"
	"testing"
)

// mustParse returns the returned proxy URL as a *url.URL for field assertions.
func mustParse(t *testing.T, raw string) *url.URL {
	t.Helper()
	u, err := url.Parse(raw)
	if err != nil {
		t.Fatalf("URL() returned unparseable value %q: %v", raw, err)
	}
	return u
}

func TestURL_RotatingGeo(t *testing.T) {
	raw, err := URL(Username("acme"), Password("s3cret"), Country("us"))
	if err != nil {
		t.Fatal(err)
	}
	u := mustParse(t, raw)

	if u.Scheme != "http" {
		t.Fatalf("scheme = %q, want http", u.Scheme)
	}
	if u.Host != "gate.proxyhat.com:8080" {
		t.Fatalf("host = %q, want gate.proxyhat.com:8080", u.Host)
	}
	if got := u.User.Username(); got != "acme-country-us" {
		t.Fatalf("proxy username = %q, want acme-country-us", got)
	}
	if pw, _ := u.User.Password(); pw != "s3cret" {
		t.Fatalf("proxy password = %q, want s3cret", pw)
	}
	if strings.Contains(u.User.Username(), "sid") {
		t.Fatalf("rotating URL must not pin a sid: %q", u.User.Username())
	}
}

func TestURL_FullTargeting(t *testing.T) {
	raw, err := URL(
		Username("acme"), Password("pw"),
		Country("US"), Region("California"), City("Los Angeles"), Filter("high"),
	)
	if err != nil {
		t.Fatal(err)
	}
	u := mustParse(t, raw)
	want := "acme-country-us-region-california-city-los_angeles-filter-high"
	if got := u.User.Username(); got != want {
		t.Fatalf("username = %q, want %q", got, want)
	}
}

func TestURL_Sticky(t *testing.T) {
	raw, err := URL(Username("acme"), Password("pw"), Country("de"), Sticky())
	if err != nil {
		t.Fatal(err)
	}
	name := mustParse(t, raw).User.Username()
	if !strings.Contains(name, "-sid-") || !strings.Contains(name, "-ttl-30m") {
		t.Fatalf("sticky URL missing sid/ttl: %q", name)
	}
	if !strings.HasPrefix(name, "acme-country-de-") {
		t.Fatalf("sticky URL lost geo prefix: %q", name)
	}

	// Two sticky URLs mint different session ids.
	raw2, _ := URL(Username("acme"), Password("pw"), Country("de"), Sticky())
	if name == mustParse(t, raw2).User.Username() {
		t.Fatalf("two sticky URLs shared a sid: %q", name)
	}
}

func TestURL_StickyTTL(t *testing.T) {
	raw, err := URL(Username("acme"), Password("pw"), StickyTTL("12h"))
	if err != nil {
		t.Fatal(err)
	}
	if name := mustParse(t, raw).User.Username(); !strings.Contains(name, "-ttl-12h") {
		t.Fatalf("custom sticky ttl not honored: %q", name)
	}
}

func TestURL_SOCKS5(t *testing.T) {
	raw, err := URL(Username("acme"), Password("pw"), WithSOCKS5())
	if err != nil {
		t.Fatal(err)
	}
	u := mustParse(t, raw)
	if u.Scheme != "socks5" {
		t.Fatalf("scheme = %q, want socks5", u.Scheme)
	}
	if u.Host != "gate.proxyhat.com:1080" {
		t.Fatalf("host = %q, want gate.proxyhat.com:1080", u.Host)
	}
}

func TestURL_NoCredentials(t *testing.T) {
	t.Setenv("PROXYHAT_USERNAME", "")
	t.Setenv("PROXYHAT_PASSWORD", "")
	t.Setenv("PROXYHAT_API_KEY", "")

	if _, err := URL(Country("us")); err == nil {
		t.Fatal("expected an error when no credentials are provided")
	}
}

func TestURL_EnvCredentials(t *testing.T) {
	t.Setenv("PROXYHAT_USERNAME", "envuser")
	t.Setenv("PROXYHAT_PASSWORD", "envpass")
	t.Setenv("PROXYHAT_API_KEY", "")

	raw, err := URL(Country("fr"))
	if err != nil {
		t.Fatal(err)
	}
	u := mustParse(t, raw)
	if got := u.User.Username(); got != "envuser-country-fr" {
		t.Fatalf("env username = %q, want envuser-country-fr", got)
	}
	if pw, _ := u.User.Password(); pw != "envpass" {
		t.Fatalf("env password = %q, want envpass", pw)
	}
}

func TestURL_ExplicitOverridesEnv(t *testing.T) {
	t.Setenv("PROXYHAT_USERNAME", "envuser")
	t.Setenv("PROXYHAT_PASSWORD", "envpass")

	raw, err := URL(Username("optuser"), Password("optpass"))
	if err != nil {
		t.Fatal(err)
	}
	if got := mustParse(t, raw).User.Username(); !strings.HasPrefix(got, "optuser-") {
		t.Fatalf("explicit option should win over env, got %q", got)
	}
}

// TestURLContext_APIKeyAutoPick exercises the API-key credential path end to end
// through URLContext against a loopback server (no external network).
func TestURLContext_APIKeyAutoPick(t *testing.T) {
	t.Setenv("PROXYHAT_USERNAME", "")
	t.Setenv("PROXYHAT_PASSWORD", "")
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"payload":[
			{"uuid":"1","proxy_username":"picked","proxy_password":"secret","traffic_limit":0}
		]}`))
	}))
	defer srv.Close()

	raw, err := URLContext(context.Background(),
		APIKey("test-key"), WithBaseURL(srv.URL), Country("gb"), Sticky())
	if err != nil {
		t.Fatal(err)
	}
	u := mustParse(t, raw)
	if !strings.HasPrefix(u.User.Username(), "picked-country-gb-sid-") {
		t.Fatalf("api-key sticky username = %q, want picked-country-gb-sid-...", u.User.Username())
	}
	if pw, _ := u.User.Password(); pw != "secret" {
		t.Fatalf("api-key password = %q, want secret", pw)
	}
}
