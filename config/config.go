package config

import (
	"errors"
	"fmt"
	"log"
	"net/netip"
	"net/url"
	"os"
	"regexp"
	"strings"

	"github.com/joho/godotenv"
)

type LynxPromptConfig struct {
	BaseURL string
	Token   string
	// ReadOnly registers only the tools that read data (LYNXPROMPT_READ_ONLY).
	ReadOnly bool
	// AllowPublish lets the write tools make content public
	// (LYNXPROMPT_ALLOW_PUBLISH).
	AllowPublish bool
	// AllowHTTP permits a plain http:// LYNXPROMPT_URL on a public host
	// (LYNXPROMPT_ALLOW_HTTP), which sends the token unencrypted.
	AllowHTTP bool
}

// DefaultBaseURL is the hosted instance.
const DefaultBaseURL = "https://lynxprompt.com"

// legacyHost is the hosted instance's former address. Released versions wrote
// it into client configs.
const legacyHost = "lynxprompt.geiser.cloud"

func LoadConfig() LynxPromptConfig {
	loadDotEnv(".env")
	return LynxPromptConfig{
		BaseURL:      migrateLegacyURL(getEnv("LYNXPROMPT_URL", DefaultBaseURL)),
		Token:        getEnv("LYNXPROMPT_TOKEN", ""),
		ReadOnly:     envBool("LYNXPROMPT_READ_ONLY"),
		AllowPublish: envBool("LYNXPROMPT_ALLOW_PUBLISH"),
		AllowHTTP:    envBool("LYNXPROMPT_ALLOW_HTTP"),
	}
}

// loadDotEnv reads a .env file, where existing variables win. It ignores the
// file for stdio, and when a token is already in the environment: the settings
// that decide where that token goes and who can use it must come from the same
// place, not from whichever folder the server starts in.
func loadDotEnv(path string) {
	if _, err := os.Stat(path); err != nil {
		return
	}
	reason := ""
	switch {
	case strings.ToLower(os.Getenv("TRANSPORT")) == "stdio":
		reason = "TRANSPORT is stdio"
	case os.Getenv("LYNXPROMPT_TOKEN") != "":
		reason = "LYNXPROMPT_TOKEN is set in the environment"
	case os.Getenv("MCP_AUTH_TOKEN") != "":
		reason = "MCP_AUTH_TOKEN is set in the environment"
	}
	if reason != "" {
		log.Printf("ignoring the .env file in the current folder: %s", reason)
		return
	}
	_ = godotenv.Load(path)
}

// Validate refuses a LYNXPROMPT_URL that is not an absolute http(s) URL, and
// a plain http:// URL to a public host unless AllowHTTP is set, because the
// API token would travel in clear text.
func (c LynxPromptConfig) Validate() error {
	u, err := url.Parse(c.BaseURL)
	if err != nil || u.Hostname() == "" {
		return errors.New("LYNXPROMPT_URL must be an absolute URL such as " + DefaultBaseURL)
	}
	switch u.Scheme {
	case "https":
		return nil
	case "http":
		if c.AllowHTTP || isPrivateHost(u.Hostname()) {
			return nil
		}
		return errors.New("LYNXPROMPT_URL uses http:// on a public host, which would send LYNXPROMPT_TOKEN in clear text; use https:// or set LYNXPROMPT_ALLOW_HTTP=true")
	default:
		return fmt.Errorf("LYNXPROMPT_URL must start with https:// (got scheme %q)", u.Scheme)
	}
}

// migrateLegacyURL maps the hosted instance's former address to the current
// one and leaves any other URL alone.
func migrateLegacyURL(raw string) string {
	u, err := url.Parse(strings.TrimSpace(raw))
	if err == nil && u.Scheme == "https" && strings.EqualFold(u.Hostname(), legacyHost) &&
		(u.Port() == "" || u.Port() == "443") && strings.Trim(u.Path, "/") == "" {
		return DefaultBaseURL
	}
	return raw
}

var (
	// tailnetV4 is the shared address space Tailscale assigns from; its IPv6
	// range is inside fc00::/7, which IsPrivate covers.
	tailnetV4 = netip.MustParsePrefix("100.64.0.0/10")

	privateSuffixes = []string{".localhost", ".local", ".lan", ".internal", ".home.arpa", ".ts.net"}
)

// asciiHost matches dot-separated, non-empty ASCII labels with an optional
// final dot. Other characters are refused because net/http normalizes them:
// some become a dot, which turns one label into a public name.
var asciiHost = regexp.MustCompile(`^[A-Za-z0-9_-]+(\.[A-Za-z0-9_-]+)*\.?$`)

// isPrivateHost reports whether host is this machine, a private or tailnet
// address, or a name that only a local resolver or a tailnet answers. A name
// without any dot, such as a Compose service, counts when it starts with a
// letter and is not a number that a resolver would read as an address.
func isPrivateHost(host string) bool {
	if ip, err := netip.ParseAddr(host); err == nil {
		ip = ip.Unmap()
		return ip.IsLoopback() || ip.IsPrivate() || ip.IsLinkLocalUnicast() || tailnetV4.Contains(ip)
	}
	if !asciiHost.MatchString(host) {
		return false
	}
	host = strings.ToLower(host)
	if !strings.Contains(host, ".") {
		return host[0] >= 'a' && host[0] <= 'z'
	}
	host = strings.TrimSuffix(host, ".")
	for _, s := range privateSuffixes {
		if strings.HasSuffix(host, s) {
			return true
		}
	}
	return false
}

func getEnv(k, d string) string {
	if v := os.Getenv(k); v != "" {
		return v
	}
	return d
}

func envBool(k string) bool {
	switch strings.ToLower(strings.TrimSpace(os.Getenv(k))) {
	case "1", "true", "yes", "on":
		return true
	}
	return false
}
