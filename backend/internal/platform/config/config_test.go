package config

import (
	"strings"
	"testing"
)

func TestTestLogin(t *testing.T) {
	t.Setenv("PLOF_DATABASE_URL", "postgres://x")
	t.Setenv("PLOF_JWT_SECRET", strings.Repeat("s", 32))
	t.Setenv("PLOF_TEST_LOGIN", "true")

	t.Setenv("PLOF_ENV", "staging")
	if c, err := FromEnv(); err != nil || !c.TestLogin {
		t.Fatalf("staging con accesso di prova e senza Google: %v", err)
	}
	t.Setenv("PLOF_ENV", "prod")
	if _, err := FromEnv(); err == nil || !strings.Contains(err.Error(), "PLOF_TEST_LOGIN") {
		t.Fatalf("prod con accesso di prova deve fallire: %v", err)
	}
	t.Setenv("PLOF_TEST_LOGIN", "")
	if _, err := FromEnv(); err == nil || !strings.Contains(err.Error(), "PLOF_GOOGLE_CLIENT_IDS") {
		t.Fatalf("prod senza Google deve fallire: %v", err)
	}
}
