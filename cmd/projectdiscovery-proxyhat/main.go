// Command projectdiscovery-proxyhat emits a ProxyHat gateway proxy URL for
// ProjectDiscovery's recon CLIs. Feed its output into a tool's proxy flag:
//
//	katana    -u https://example.com -proxy      "$(projectdiscovery-proxyhat url -country us)"
//	httpx     -l hosts.txt           -http-proxy "$(projectdiscovery-proxyhat url -country de -sticky)"
//	subfinder -d example.com         -proxy      "$(projectdiscovery-proxyhat url -country gb)"
package main

import (
	"context"
	"flag"
	"fmt"
	"os"

	proxyhaturl "github.com/ProxyHatCom/projectdiscovery-proxyhat"
)

const usage = `projectdiscovery-proxyhat — emit a ProxyHat gateway proxy URL for katana / httpx / subfinder.

Usage:
  projectdiscovery-proxyhat url [flags]

Feed the output into a tool's proxy flag (katana/subfinder: -proxy, httpx: -http-proxy):
  katana    -u https://example.com -proxy      "$(projectdiscovery-proxyhat url -country us)"
  httpx     -l hosts.txt           -http-proxy "$(projectdiscovery-proxyhat url -country de -sticky)"
  subfinder -d example.com         -proxy      "$(projectdiscovery-proxyhat url -country gb)"

Run "projectdiscovery-proxyhat url -h" for the full flag list.
`

func main() {
	// Library errors are already namespaced ("projectdiscovery-proxyhat: ..."),
	// so print raw to avoid a doubled prefix; main-level errors add it inline.
	if err := run(os.Args[1:]); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}

func run(args []string) error {
	if len(args) == 0 {
		fmt.Fprint(os.Stderr, usage)
		return fmt.Errorf("projectdiscovery-proxyhat: expected a subcommand (url)")
	}
	switch args[0] {
	case "url":
		return runURL(args[1:])
	case "-h", "--help", "help":
		fmt.Fprint(os.Stdout, usage)
		return nil
	default:
		return fmt.Errorf("projectdiscovery-proxyhat: unknown subcommand %q (try: url)", args[0])
	}
}

func runURL(args []string) error {
	fs := flag.NewFlagSet("url", flag.ContinueOnError)
	fs.Usage = func() {
		fmt.Fprintln(os.Stderr, "Usage: projectdiscovery-proxyhat url [flags]")
		fmt.Fprintln(os.Stderr, "Prints a ProxyHat gateway proxy URL to stdout.")
		fmt.Fprintln(os.Stderr, "\nFlags:")
		fs.PrintDefaults()
	}

	country := fs.String("country", "", "exit country ISO code (e.g. us, de); omit for no constraint")
	region := fs.String("region", "", "exit region/state slug (e.g. california); required with -city")
	city := fs.String("city", "", "exit city slug (e.g. los_angeles); requires -region")
	filter := fs.String("filter", "", "AI IP-quality tier (e.g. high, medium)")
	sticky := fs.Bool("sticky", false, "pin one residential IP (default: rotate a fresh IP per connection)")
	stickyTTL := fs.String("sticky-ttl", "", "sticky session lifetime (e.g. 30m, 12h); implies -sticky")
	socks5 := fs.Bool("socks5", false, "use the SOCKS5 gateway (port 1080) instead of HTTP (port 8080)")
	username := fs.String("username", "", "gateway proxy_username (or PROXYHAT_USERNAME)")
	password := fs.String("password", "", "gateway proxy_password (or PROXYHAT_PASSWORD)")
	apiKey := fs.String("api-key", "", "ProxyHat API key to auto-select a sub-user (or PROXYHAT_API_KEY)")
	subUser := fs.String("sub-user", "", "sub-user name or uuid to select with -api-key (or PROXYHAT_SUBUSER)")

	if err := fs.Parse(args); err != nil {
		return err
	}

	if *city != "" && (*region == "" || *region == "any") {
		return fmt.Errorf("-city %q requires -region (e.g. -region california -city los_angeles)", *city)
	}

	opts := []proxyhaturl.Option{
		proxyhaturl.Country(*country),
		proxyhaturl.Region(*region),
		proxyhaturl.City(*city),
		proxyhaturl.Filter(*filter),
		proxyhaturl.Username(*username),
		proxyhaturl.Password(*password),
		proxyhaturl.APIKey(*apiKey),
		proxyhaturl.SubUser(*subUser),
	}
	if *sticky {
		opts = append(opts, proxyhaturl.Sticky())
	}
	if *stickyTTL != "" {
		opts = append(opts, proxyhaturl.StickyTTL(*stickyTTL))
	}
	if *socks5 {
		opts = append(opts, proxyhaturl.WithSOCKS5())
	}

	u, err := proxyhaturl.URLContext(context.Background(), opts...)
	if err != nil {
		return err
	}
	fmt.Println(u)
	return nil
}
