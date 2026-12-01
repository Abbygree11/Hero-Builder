package application

import (
	"fmt"
	"net"
	"net/netip"
	"strconv"
	"strings"
)

// ServerConfig contains secrets. Never log the struct or raw environment.
type ServerConfig struct {
	Addr         string
	Origin       string
	DatabaseDSN  string
	ClientID     string
	ClientSecret string
	Development  bool

	StarterPreview bool
	CompendiumDir  string
}

func LoadServerConfig(getenv func(string) string) (ServerConfig, error) {
	c := ServerConfig{
		Addr:         getenv("HB_ADDR"),
		Origin:       getenv("HB_ORIGIN"),
		DatabaseDSN:  getenv("HB_DATABASE_DSN"),
		ClientID:     getenv("HB_GOOGLE_CLIENT_ID"),
		ClientSecret: getenv("HB_GOOGLE_CLIENT_SECRET"),
	}
	c.CompendiumDir = getenv("HB_COMPENDIUM_DIR")
	if c.Addr == "" {
		c.Addr = "127.0.0.1:8080"
	}
	switch getenv("HB_DEVELOPMENT") {
	case "", "false":
	case "true":
		c.Development = true
	default:
		return ServerConfig{}, fmt.Errorf("HB_DEVELOPMENT must be true or false")
	}
	switch getenv("HB_STARTER_PREVIEW") {
	case "", "false":
	case "true":
		c.StarterPreview = true
	default:
		return ServerConfig{}, fmt.Errorf("HB_STARTER_PREVIEW must be true or false")
	}
	if err := c.Validate(); err != nil {
		return ServerConfig{}, err
	}
	return c, nil
}

func (c ServerConfig) Validate() error {
	if c.CompendiumDir != "" && !c.StarterPreview {
		return fmt.Errorf("HB_COMPENDIUM_DIR requires HB_STARTER_PREVIEW=true")
	}
	if c.StarterPreview && !c.Development {
		return fmt.Errorf("HB_STARTER_PREVIEW requires HB_DEVELOPMENT=true")
	}
	host, port, err := net.SplitHostPort(c.Addr)
	if err != nil {
		return fmt.Errorf("HB_ADDR must be a numeric loopback address and port")
	}
	ip, err := netip.ParseAddr(host)
	n, portErr := strconv.Atoi(port)
	if err != nil || !ip.IsLoopback() || ip.Zone() != "" || portErr != nil || n < 1 || n > 65535 || strconv.Itoa(n) != port {
		return fmt.Errorf("HB_ADDR must be a numeric loopback address and port")
	}
	u, err := validateOrigin(c.Origin, c.Development)
	if err != nil {
		return fmt.Errorf("invalid HB_ORIGIN")
	}
	// The initial server is not a public TLS endpoint. An HTTPS origin
	// requires a separate reverse proxy preserving the configured Host.
	if u.Scheme == "http" {
		p := u.Port()
		if p == "" {
			p = "80"
		}
		if p != port {
			return fmt.Errorf("development origin port must match HB_ADDR")
		}
		if u.Hostname() != "localhost" && u.Hostname() != host {
			return fmt.Errorf("development origin host must match HB_ADDR or localhost")
		}
	}
	for _, v := range []struct {
		name  string
		value string
	}{
		{"HB_DATABASE_DSN", c.DatabaseDSN},
		{"HB_GOOGLE_CLIENT_ID", c.ClientID},
		{"HB_GOOGLE_CLIENT_SECRET", c.ClientSecret},
	} {
		if strings.TrimSpace(v.value) == "" {
			return fmt.Errorf("%s is required", v.name)
		}
	}
	return nil
}
