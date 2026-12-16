// Command example prints a ProxyHat gateway proxy URL and shows how to hand it
// to a ProjectDiscovery CLI. In practice you'd use the projectdiscovery-proxyhat
// CLI in a shell substitution instead of embedding the library — this just
// demonstrates the library API.
//
// Run it with gateway credentials in the environment:
//
//	PROXYHAT_USERNAME=... PROXYHAT_PASSWORD=... go run ./examples
//
// or let an API key auto-select an active sub-user:
//
//	PROXYHAT_API_KEY=... go run ./examples
package main

import (
	"fmt"
	"log"

	proxyhaturl "github.com/ProxyHatCom/projectdiscovery-proxyhat"
)

func main() {
	// Rotating US residential IPs (a fresh IP per connection). Swap Country for
	// your target, add proxyhaturl.Sticky() to pin one IP, or
	// proxyhaturl.WithSOCKS5() for SOCKS5.
	u, err := proxyhaturl.URL(
		proxyhaturl.Country("us"),
		// proxyhaturl.Region("california"),
		// proxyhaturl.City("los_angeles"),
		// proxyhaturl.Filter("high"),
		// proxyhaturl.Sticky(),
	)
	if err != nil {
		log.Fatal(err)
	}

	fmt.Println(u)
	fmt.Printf("\nkatana    -u https://example.com -proxy      %q\n", u)
	fmt.Printf("httpx     -l hosts.txt           -http-proxy %q\n", u)
	fmt.Printf("subfinder -d example.com         -proxy      %q\n", u)
}
