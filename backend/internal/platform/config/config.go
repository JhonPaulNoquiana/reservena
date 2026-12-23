package config

import (
	"fmt"
	"log/slog"
	"net"
	"net/url"
	"regexp"
	"strconv"
	"strings"
	"time"

	"github.com/JhonPaulNoquiana/reservena/backend/internal/platform/authn"
	"github.com/JhonPaulNoquiana/reservena/backend/internal/platform/database"
)

type Config struct {
	Database                                                                   database.Config
	Auth                                                                       authn.Config
	AppName, Environment, Host                                                 string
	Port                                                                       int
	ReadTimeout, ReadHeaderTimeout, WriteTimeout, IdleTimeout, ShutdownTimeout time.Duration
	AllowedOrigins                                                             []string
	LogLevel                                                                   slog.Level
}

func Load(lookup func(string) string) (Config, error) {
	value := func(key, fallback string) string {
		if v := lookup(key); v != "" {
			return v
		}
		return fallback
	}
	c := Config{AppName: value("APP_NAME", "reservena-api"), Environment: value("APP_ENV", "development"), Host: value("HTTP_HOST", "127.0.0.1")}
	if c.Environment != "development" && c.Environment != "test" && c.Environment != "staging" && c.Environment != "production" {
		return c, fmt.Errorf("APP_ENV must be development, test, staging or production")
	}
	if !regexp.MustCompile(`^[a-z][a-z0-9-]{0,63}$`).MatchString(c.AppName) {
		return c, fmt.Errorf("APP_NAME must be a lowercase service identifier of 1 to 64 characters")
	}
	if net.ParseIP(c.Host) == nil && c.Host != "localhost" {
		return c, fmt.Errorf("HTTP_HOST must be an IP address or localhost")
	}
	port, err := strconv.Atoi(value("HTTP_PORT", "8080"))
	if err != nil || port < 1 || port > 65535 {
		return c, fmt.Errorf("HTTP_PORT must be between 1 and 65535")
	}
	c.Port = port
	for _, setting := range []struct {
		key, fallback string
		target        *time.Duration
	}{
		{"HTTP_READ_TIMEOUT", "10s", &c.ReadTimeout}, {"HTTP_READ_HEADER_TIMEOUT", "5s", &c.ReadHeaderTimeout},
		{"HTTP_WRITE_TIMEOUT", "15s", &c.WriteTimeout}, {"HTTP_IDLE_TIMEOUT", "60s", &c.IdleTimeout}, {"HTTP_SHUTDOWN_TIMEOUT", "10s", &c.ShutdownTimeout},
	} {
		d, e := time.ParseDuration(value(setting.key, setting.fallback))
		if e != nil || d <= 0 || d > 5*time.Minute {
			return c, fmt.Errorf("%s must be a positive duration no greater than 5m", setting.key)
		}
		*setting.target = d
	}
	if c.ReadHeaderTimeout > c.ReadTimeout {
		return c, fmt.Errorf("HTTP_READ_HEADER_TIMEOUT cannot exceed HTTP_READ_TIMEOUT")
	}
	var level slog.Level
	levelName := strings.ToLower(value("LOG_LEVEL", "info"))
	if levelName != "debug" && levelName != "info" && levelName != "warn" && levelName != "error" {
		return c, fmt.Errorf("LOG_LEVEL must be debug, info, warn or error")
	}
	if err := level.UnmarshalText([]byte(levelName)); err != nil {
		return c, fmt.Errorf("LOG_LEVEL must be debug, info, warn or error")
	}
	c.LogLevel = level
	origins := lookup("CORS_ALLOWED_ORIGINS")
	if origins == "" {
		if c.Environment == "production" || c.Environment == "staging" {
			return c, fmt.Errorf("CORS_ALLOWED_ORIGINS is required outside development/test")
		}
		origins = "http://localhost:5173"
	}
	for _, raw := range strings.Split(origins, ",") {
		origin := strings.TrimSpace(raw)
		u, e := url.Parse(origin)
		if e != nil || u.Host == "" || u.Hostname() == "" || u.User != nil || u.Path != "" || u.RawQuery != "" || u.ForceQuery || u.Fragment != "" || (u.Scheme != "http" && u.Scheme != "https") || strings.Contains(origin, "*") {
			return c, fmt.Errorf("CORS_ALLOWED_ORIGINS must contain exact HTTP(S) origins without paths or credentials")
		}
		if p := u.Port(); p != "" {
			n, e := strconv.Atoi(p)
			if e != nil || n < 1 || n > 65535 {
				return c, fmt.Errorf("CORS origin port is invalid")
			}
		}
		if (c.Environment == "production" || c.Environment == "staging") && u.Scheme != "https" {
			return c, fmt.Errorf("CORS_ALLOWED_ORIGINS requires HTTPS outside development/test")
		}
		c.AllowedOrigins = append(c.AllowedOrigins, origin)
	}
	c.Database, err = database.Load(lookup, c.Environment)
	if err != nil {
		return c, err
	}
	c.Auth, err = authn.Load(lookup, c.Environment)
	if err != nil {
		return c, err
	}
	if c.Auth.Enabled && !c.Database.Enabled {
		return c, fmt.Errorf("DATABASE_ENABLED must be true when AUTH_ENABLED is true")
	}
	return c, nil
}

func (c Config) Address() string { return net.JoinHostPort(c.Host, strconv.Itoa(c.Port)) }
