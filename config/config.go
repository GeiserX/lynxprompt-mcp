package config

import (
	"errors"
	"fmt"
	"net/netip"
	"net/url"
	"os"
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

	// loadErr is a .env problem that Validate reports.
	loadErr error
}

// DefaultBaseURL is the hosted instance.
const DefaultBaseURL = "https://lynxprompt.com"

// legacyHost is the hosted instance's former address. Released versions wrote
// it into client configs.
const legacyHost = "lynxprompt.geiser.cloud"

// envKeys are the settings a .env file may carry.
var envKeys = []string{
	"LYNXPROMPT_URL", "LYNXPROMPT_TOKEN", "LYNXPROMPT_READ_ONLY",
	"LYNXPROMPT_ALLOW_PUBLISH", "LYNXPROMPT_ALLOW_HTTP", "TRANSPORT",
	"LISTEN_ADDR", "MCP_AUTH_TOKEN", "MCP_ALLOWED_ORIGINS",
}

func LoadConfig() LynxPromptConfig {
	var loadErr error
	if strings.ToLower(os.Getenv("TRANSPORT")) != "stdio" {
		loadErr = loadDotEnv(".env")
	}
	return LynxPromptConfig{
		BaseURL:      migrateLegacyURL(getEnv("LYNXPROMPT_URL", DefaultBaseURL)),
		Token:        getEnv("LYNXPROMPT_TOKEN", ""),
		ReadOnly:     envBool("LYNXPROMPT_READ_ONLY"),
		AllowPublish: envBool("LYNXPROMPT_ALLOW_PUBLISH"),
		AllowHTTP:    envBool("LYNXPROMPT_ALLOW_HTTP"),
		loadErr:      loadErr,
	}
}

// loadDotEnv copies this server's own settings from a .env file into the
// environment, where existing variables win. The token stays with the server
// it was configured for: a file in the current folder cannot pick the URL for
// a token that came from the environment.
func loadDotEnv(path string) error {
	vals, err := godotenv.Read(path)
	if err != nil {
		return nil // no readable .env: the environment is the whole config
	}
	if _, set := os.LookupEnv("LYNXPROMPT_URL"); !set && os.Getenv("LYNXPROMPT_TOKEN") != "" {
		if u := vals["LYNXPROMPT_URL"]; u != "" && migrateLegacyURL(u) != DefaultBaseURL {
			return errors.New("LYNXPROMPT_TOKEN comes from the environment but LYNXPROMPT_URL from .env; set both in the same place")
		}
	}
	for _, k := range envKeys {
		v, ok := vals[k]
		if _, set := os.LookupEnv(k); ok && !set {
			_ = os.Setenv(k, v)
		}
	}
	return nil
}

// Validate refuses a LYNXPROMPT_URL that is not an absolute http(s) URL, and
// a plain http:// URL to a public host unless AllowHTTP is set, because the
// API token would travel in clear text.
func (c LynxPromptConfig) Validate() error {
	if c.loadErr != nil {
		return c.loadErr
	}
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

// isPrivateHost reports whether host is this machine, a private or tailnet
// address, or a name that only a local resolver or a tailnet answers. A name
// without a dot, such as a Compose service, counts when it starts with a
// letter and is not a number that a resolver would read as an address.
func isPrivateHost(host string) bool {
	if ip, err := netip.ParseAddr(host); err == nil {
		ip = ip.Unmap()
		return ip.IsLoopback() || ip.IsPrivate() || ip.IsLinkLocalUnicast() || tailnetV4.Contains(ip)
	}
	host = strings.ToLower(strings.TrimSuffix(host, "."))
	for _, s := range privateSuffixes {
		if strings.HasSuffix(host, s) {
			return true
		}
	}
	return host != "" && !strings.ContainsAny(host, ".:") && host[0] >= 'a' && host[0] <= 'z'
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
