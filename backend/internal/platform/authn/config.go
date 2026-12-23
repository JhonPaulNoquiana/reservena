package authn

import (
	"errors"
	"net"
	"net/url"
	"regexp"
	"time"
)

var projectHost = regexp.MustCompile("^[a-z0-9-]+[.]supabase[.]co$")

type Config struct {
	Enabled                 bool
	Issuer, JWKS, Algorithm string
	Timeout, CacheTTL       time.Duration
}

func Load(lookup func(string) string, env string) (Config, error) {
	var c Config
	switch lookup("AUTH_ENABLED") {
	case "", "false":
		if env == "production" || env == "staging" {
			return c, errors.New("AUTH_ENABLED must be true outside development/test")
		}
		return c, nil
	case "true":
		c.Enabled = true
	default:
		return c, errors.New("AUTH_ENABLED must be true or false")
	}
	u, err := url.Parse(lookup("SUPABASE_URL"))
	if err != nil || u.User != nil || u.RawQuery != "" || u.ForceQuery || u.Fragment != "" || (u.Path != "" && u.Path != "/") {
		return c, errors.New("SUPABASE_URL must be an approved Auth origin")
	}
	ip := net.ParseIP(u.Hostname())
	loopback := u.Hostname() == "localhost" || (ip != nil && ip.IsLoopback())
	hosted := u.Scheme == "https" && u.Port() == "" && projectHost.MatchString(u.Hostname())
	local := (env == "test" || env == "development") && loopback && (u.Scheme == "http" || u.Scheme == "https")
	if !hosted && !local {
		return c, errors.New("SUPABASE_URL must be an approved Auth origin")
	}
	c.Issuer = u.Scheme + "://" + u.Host + "/auth/v1"
	c.JWKS = c.Issuer + "/.well-known/jwks.json"
	c.Algorithm = lookup("AUTH_JWT_ALGORITHM")
	if c.Algorithm == "" {
		c.Algorithm = "ES256"
	}
	if c.Algorithm != "ES256" && c.Algorithm != "RS256" {
		return c, errors.New("AUTH_JWT_ALGORITHM must be ES256 or RS256")
	}
	c.Timeout, c.CacheTTL = 2*time.Second, 5*time.Minute
	for _, setting := range []struct {
		key      string
		min, max time.Duration
		dst      *time.Duration
	}{
		{"AUTH_HTTP_TIMEOUT", time.Second, 5 * time.Second, &c.Timeout},
		{"AUTH_JWKS_CACHE_TTL", 15 * time.Second, 10 * time.Minute, &c.CacheTTL},
	} {
		if v := lookup(setting.key); v != "" {
			d, err := time.ParseDuration(v)
			if err != nil || d < setting.min || d > setting.max {
				return c, errors.New(setting.key + " is outside its supported duration range")
			}
			*setting.dst = d
		}
	}
	return c, nil
}
