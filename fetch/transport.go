package fetch

import (
	"context"
	"fmt"
	"net"
	"net/http"
	"net/url"
	"strings"
	"time"
)

type transportConfig struct {
	allowPrivateIPs bool
	dialer          *net.Dialer
}

// NewHTTPClient builds an SSRF-hardened http.Client with redirect validation.
func NewHTTPClient(cfg transportConfig, timeout time.Duration, maxRedirects int) *http.Client {
	if maxRedirects <= 0 {
		maxRedirects = 5
	}
	dialer := cfg.dialer
	if dialer == nil {
		dialer = &net.Dialer{Timeout: 10 * time.Second, KeepAlive: 30 * time.Second}
	}
	transport := &http.Transport{
		DialContext: func(ctx context.Context, network, address string) (net.Conn, error) {
			host, port, err := net.SplitHostPort(address)
			if err != nil {
				return nil, err
			}
			if cfg.allowPrivateIPs {
				return dialer.DialContext(ctx, network, address)
			}
			if ip := net.ParseIP(host); ip != nil {
				if !isPublicIP(normalizeIP(ip)) {
					return nil, ErrSSRFBlocked
				}
				return dialer.DialContext(ctx, network, address)
			}
			ips, err := dialer.Resolver.LookupIPAddr(ctx, host)
			if err != nil {
				return nil, fmt.Errorf("fetch: dns lookup %s: %w", host, err)
			}
			var lastErr error
			for _, ipa := range ips {
				if !isPublicIP(normalizeIP(ipa.IP)) {
					return nil, ErrSSRFBlocked
				}
				target := net.JoinHostPort(ipa.IP.String(), port)
				conn, dialErr := dialer.DialContext(ctx, network, target)
				if dialErr == nil {
					return conn, nil
				}
				lastErr = dialErr
			}
			if lastErr != nil {
				return nil, lastErr
			}
			return nil, ErrSSRFBlocked
		},
		DisableKeepAlives: false,
	}
	redirects := 0
	checkRedirect := func(req *http.Request, via []*http.Request) error {
		if len(via) >= maxRedirects {
			return ErrTooManyRedirects
		}
		if err := validateRequestURL(req.Context(), req.URL, cfg.allowPrivateIPs, dialer); err != nil {
			return err
		}
		redirects++
		return nil
	}
	return &http.Client{
		Timeout:       timeout,
		Transport:     transport,
		CheckRedirect: checkRedirect,
	}
}

func validateRequestURL(ctx context.Context, u *url.URL, allowPrivate bool, dialer *net.Dialer) error {
	if u == nil {
		return ErrInvalidURL
	}
	scheme := strings.ToLower(u.Scheme)
	if scheme != "http" && scheme != "https" {
		return fmt.Errorf("%w: scheme %q", ErrInvalidURL, u.Scheme)
	}
	host := u.Hostname()
	if host == "" {
		return ErrInvalidURL
	}
	return assertPublicHost(ctx, host, allowPrivate, dialer)
}

func assertPublicHost(ctx context.Context, host string, allowPrivate bool, dialer *net.Dialer) error {
	if allowPrivate {
		return nil
	}
	if ip := net.ParseIP(host); ip != nil {
		if !isPublicIP(normalizeIP(ip)) {
			return ErrSSRFBlocked
		}
		return nil
	}
	ips, err := dialer.Resolver.LookupIPAddr(ctx, host)
	if err != nil {
		return fmt.Errorf("fetch: dns lookup %s: %w", host, err)
	}
	if len(ips) == 0 {
		return fmt.Errorf("fetch: no addresses for %s", host)
	}
	for _, ipa := range ips {
		if !isPublicIP(normalizeIP(ipa.IP)) {
			return ErrSSRFBlocked
		}
	}
	return nil
}

func normalizeIP(ip net.IP) net.IP {
	if v4 := ip.To4(); v4 != nil {
		return v4
	}
	// Handle IPv4-mapped IPv6.
	if len(ip) == net.IPv6len {
		if ip[0] == 0 && ip[1] == 0 && ip[2] == 0 && ip[3] == 0 &&
			ip[4] == 0 && ip[5] == 0 && ip[6] == 0 && ip[7] == 0 &&
			ip[8] == 0 && ip[9] == 0 && ip[10] == 0xff && ip[11] == 0xff {
			return net.IP(ip[12:16])
		}
	}
	return ip
}

func isPublicIP(ip net.IP) bool {
	if len(ip) == 0 {
		return false
	}
	if ip.IsLoopback() || ip.IsPrivate() || ip.IsLinkLocalUnicast() || ip.IsLinkLocalMulticast() {
		return false
	}
	if ip.IsMulticast() || ip.IsUnspecified() {
		return false
	}
	// CGNAT 100.64.0.0/10
	if ip4 := ip.To4(); ip4 != nil {
		if ip4[0] == 100 && ip4[1] >= 64 && ip4[1] <= 127 {
			return false
		}
		if ip4[0] == 169 && ip4[1] == 254 {
			return false
		}
		return true
	}
	// IPv6 unique local fc00::/7
	if ip[0]&0xfe == 0xfc {
		return false
	}
	return true
}

// DialValidatedHost opens a TCP connection to host:port after SSRF checks,
// dialing a resolved public IP directly when private addresses are disallowed.
func DialValidatedHost(ctx context.Context, network, host, port string, allowPrivate bool) (net.Conn, error) {
	dialer := &net.Dialer{Timeout: 10 * time.Second}
	if err := assertPublicHost(ctx, host, allowPrivate, dialer); err != nil {
		return nil, err
	}
	if allowPrivate {
		return dialer.DialContext(ctx, network, net.JoinHostPort(host, port))
	}
	ips, err := dialer.Resolver.LookupIPAddr(ctx, host)
	if err != nil {
		return nil, err
	}
	var lastErr error
	for _, ipa := range ips {
		if !isPublicIP(normalizeIP(ipa.IP)) {
			continue
		}
		addr := net.JoinHostPort(ipa.IP.String(), port)
		conn, err := dialer.DialContext(ctx, network, addr)
		if err == nil {
			return conn, nil
		}
		lastErr = err
	}
	if lastErr != nil {
		return nil, lastErr
	}
	return nil, ErrSSRFBlocked
}
