package jmap

import (
	"fmt"
	"net"
	"strings"
)

// Discover finds the JMAP Session Endpoint for a domain using DNS SRV
// lookup for _jmap._tcp (RFC 8620 Section 2.2).
func Discover(domain string) (string, error) {
	_, srvs, err := net.LookupSRV("jmap", "tcp", domain)
	if err != nil {
		return "", fmt.Errorf("jmap discover: %w", err)
	}
	if len(srvs) < 1 {
		return "", fmt.Errorf("jmap discover: no SRV records found for %s", domain)
	}

	srv := srvs[0]
	var b strings.Builder
	b.WriteString("https://")
	b.WriteString(strings.TrimSuffix(srv.Target, "."))
	if srv.Port > 0 {
		fmt.Fprintf(&b, ":%d", srv.Port)
	}
	b.WriteString("/.well-known/jmap")
	return b.String(), nil
}
