package database

import (
	"net/url"
	"testing"
)

func TestConnectionModeMatchesEndpoint(t *testing.T) {
	values := settings(t)
	values["DATABASE_CONNECTION_MODE"] = "session"
	if _, err := load(values, "test"); err == nil {
		t.Fatal("direct endpoint silently accepted as Session Pooler")
	}
	u, _ := url.Parse(values["DATABASE_URL"])
	u.Host = "unit.pooler.supabase.com:5432"
	values["DATABASE_URL"] = u.String()
	values["DATABASE_ALLOWED_HOST"] = "unit.pooler.supabase.com"
	if c, err := load(values, "test"); err != nil || c.Mode != "session" {
		t.Fatal("valid Session Pooler policy rejected")
	}
	values["DATABASE_CONNECTION_MODE"] = "direct"
	if _, err := load(values, "test"); err == nil {
		t.Fatal("Session Pooler silently accepted as direct")
	}
}
