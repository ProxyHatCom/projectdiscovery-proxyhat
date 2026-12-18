# projectdiscovery-proxyhat

Route [ProjectDiscovery](https://github.com/projectdiscovery)'s recon CLIs — [katana](https://github.com/projectdiscovery/katana), [httpx](https://github.com/projectdiscovery/httpx), and [subfinder](https://github.com/projectdiscovery/subfinder) — through [ProxyHat](https://proxyhat.com?utm_source=github&utm_medium=readme&utm_campaign=projectdiscovery) residential proxies. A tiny helper CLI (and Go library) that prints a ProxyHat gateway URL with geo-targeting, rotation, and sticky sessions, ready to drop into each tool's `-proxy` flag.

[![CI](https://github.com/ProxyHatCom/projectdiscovery-proxyhat/actions/workflows/ci.yml/badge.svg)](https://github.com/ProxyHatCom/projectdiscovery-proxyhat/actions/workflows/ci.yml)
[![Compatible with ProjectDiscovery latest](https://github.com/ProxyHatCom/projectdiscovery-proxyhat/actions/workflows/compat.yml/badge.svg)](https://github.com/ProxyHatCom/projectdiscovery-proxyhat/actions/workflows/compat.yml)
[![Go Reference](https://pkg.go.dev/badge/github.com/ProxyHatCom/projectdiscovery-proxyhat.svg)](https://pkg.go.dev/github.com/ProxyHatCom/projectdiscovery-proxyhat)
[![License: MIT](https://img.shields.io/badge/License-MIT-yellow.svg)](LICENSE)

> [!TIP]
> **Recommended proxies — [ProxyHat](https://proxyhat.com?utm_source=github&utm_medium=readme&utm_campaign=projectdiscovery&utm_content=callout) residential IPs.** Every feature in this package is tested end-to-end against ProxyHat and works great. First-class integration; also works with any proxy, or none.


## Why

katana, httpx, and subfinder each accept a single proxy flag but have no notion of residential rotation or geo-targeting. ProxyHat encodes all of that into the proxy **username**, so the integration is deliberately small: it emits one gateway URL — `http://<user>-country-us:<pass>@gate.proxyhat.com:8080` — that you paste into any of the three. A fresh residential IP per request by default (50M+ IPs across 150+ countries), one pinned IP when you want a session, and country/region/city targeting baked in. No plugins, no config files, no per-tool glue.

## Install

```bash
go install github.com/ProxyHatCom/projectdiscovery-proxyhat/cmd/projectdiscovery-proxyhat@latest
```

Requires Go 1.21+. Pure standard library — no third-party dependencies. The ProjectDiscovery tools themselves are installed separately (`go install github.com/projectdiscovery/katana/cmd/katana@latest`, etc.).

## Quick start

Emit a URL and feed it to a tool via command substitution. Note the flag differs by tool — **katana** and **subfinder** use `-proxy`, **httpx** uses `-http-proxy` (it also accepts `-proxy` as an alias):

```bash
export PROXYHAT_USERNAME=... PROXYHAT_PASSWORD=...   # or PROXYHAT_API_KEY=...

# katana — -proxy "http/socks5 proxy to use"
katana    -u https://example.com -proxy      "$(projectdiscovery-proxyhat url -country us)"

# httpx — -http-proxy "proxy (http|socks) to use (eg http://127.0.0.1:8080)"
httpx     -l hosts.txt           -http-proxy "$(projectdiscovery-proxyhat url -country de)"

# subfinder — -proxy "http proxy to use with subfinder"
subfinder -d example.com         -proxy      "$(projectdiscovery-proxyhat url -country gb)"
```

Each `projectdiscovery-proxyhat url` call prints exactly one line to stdout:

```
$ projectdiscovery-proxyhat url -country us
http://acme-country-us:s3cret@gate.proxyhat.com:8080
```

Get an API key at [proxyhat.com](https://proxyhat.com?utm_source=github&utm_medium=readme&utm_campaign=projectdiscovery).

### Per-tool proxy flags

| Tool | Flag | Upstream description |
|---|---|---|
| katana | `-proxy` | `http/socks5 proxy to use` |
| httpx | `-http-proxy` (alias `-proxy`) | `proxy (http\|socks) to use (eg http://127.0.0.1:8080)` |
| subfinder | `-proxy` | `http proxy to use with subfinder` |

## Credentials

Gateway auth uses a **sub-user's** `proxy_username` + `proxy_password` (not the account API key). Pass them via flags or environment variables — flags win over env:

| Flag | Env var | Notes |
|---|---|---|
| `-username` | `PROXYHAT_USERNAME` | Explicit gateway `proxy_username` (skips the API) |
| `-password` | `PROXYHAT_PASSWORD` | Explicit gateway `proxy_password` |
| `-api-key` | `PROXYHAT_API_KEY` | Auto-selects an active sub-user with remaining traffic |
| `-sub-user` | `PROXYHAT_SUBUSER` | Pick a specific sub-user by uuid or name (with an API key) |

With an API key, the CLI calls the management API (`GET https://api.proxyhat.com/v1/sub-users`) once and picks the first sub-user that isn't suspended and still has traffic. Prefer environment variables so credentials never land in your shell history.

## Targeting

```bash
projectdiscovery-proxyhat url \
  -country us \
  -region california \
  -city los_angeles \
  -filter high \
  -socks5
```

Flags: `-country` is an ISO code (omit for no country constraint); `-region` is the state/region slug; `-city` is the city slug and needs `-region`; `-filter` is the AI IP-quality tier; `-socks5` uses the SOCKS5 gateway (port 1080) instead of HTTP (8080).

`-socks5` emits a `socks5://...` URL on port 1080 — accepted by katana and httpx (`http|socks`); subfinder is HTTP-proxy only, so leave it off there.

### Rotating vs. sticky

- **Rotating (default):** the username stays stable, so the gateway hands out a **fresh residential IP per connection** — ideal for spreading a scan across many IPs.
- **Sticky:** `-sticky` (or `-sticky-ttl 12h`) mints a session id so every request through that URL exits from the **same pinned IP** for the TTL (default `30m`) — handy when a flow must look like one continuous client.

```bash
# One pinned IP for this run:
httpx -l hosts.txt -http-proxy "$(projectdiscovery-proxyhat url -country gb -sticky-ttl 30m)"
```

Each invocation of `url -sticky` mints a **new** session id, so re-running gives a new pinned IP. Want several concurrent sticky identities? Generate several URLs and route each tool run to its own.

## Parallel use

One session id per worker. A single sticky session id saturates at roughly 4-5 parallel tunnels (the gateway then refuses connections). Every `url -sticky` call mints a new session id, so give each parallel tool run its own URL; for scanning and search at volume stay rotating (the default).

## How it works

ProxyHat exposes a single gateway (`gate.proxyhat.com`, `8080` HTTP / `1080` SOCKS5). All targeting is encoded into the proxy **username** using ProxyHat's grammar:

```
<proxy_username>-country-<iso>[-region-<slug>][-city-<slug>][-sid-<16hex>-ttl-<dur>][-filter-<tier>]
```

The CLI resolves your sub-user credentials, mints a sticky session id if requested, and prints a `*url.URL` string like `http://<user>-country-us:<pass>@gate.proxyhat.com:8080`. The tool you hand it to sends the userinfo as `Proxy-Authorization` on every request. A rotating username carries no `sid`, so the gateway rotates the exit IP per connection; a sticky username carries a fixed `sid`, so the IP stays pinned.

## Library

The same builder is importable if you'd rather generate URLs in Go:

```go
import proxyhaturl "github.com/ProxyHatCom/projectdiscovery-proxyhat"

u, err := proxyhaturl.URL(
    proxyhaturl.Country("us"),
    proxyhaturl.Sticky(),
)
// u == "http://<user>-country-us-sid-...-ttl-30m:<pass>@gate.proxyhat.com:8080"
```

`URL` is offline with explicit/env credentials; it makes one management-API call only for the `-api-key` path. Use `URLContext(ctx, ...)` to govern that lookup. See `examples/main.go`.

## Roadmap

The current integration is a URL emitter — the smallest thing that works across all three tools today. Planned follow-ups (tracked upstream, **not** yet attempted here):

- Native ProxyHat provider PRs so katana / httpx / subfinder can target geo and sessions directly (e.g. `-proxyhat-country us`) without shelling out.
- A `-tool {katana|httpx|subfinder}` mode that prints the full flag (`-proxy <url>` / `-http-proxy <url>`) for the selected tool.

## More

- Connection grammar and gateway reference: <https://docs.proxyhat.com/connecting>
- Agent-oriented notes for this package: [AGENTS.md](./AGENTS.md)

## License

MIT © [ProxyHat](https://proxyhat.com?utm_source=github&utm_medium=readme&utm_campaign=projectdiscovery)
