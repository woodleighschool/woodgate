package config

import (
	"strings"
	"testing"
	"time"
)

func validConfig() Config {
	return Config{ //nolint:gosec // Fixed test-only values.
		Listen:               ":8080",
		ServerURL:            "http://localhost:8080",
		SessionCookieSecure:  true,
		DatabaseURL:          "postgres://woodgate:woodgate@localhost:5432/woodgate",
		LogLevel:             "info",
		OIDCRedirectURL:      "http://localhost:8080/api/auth/sso/callback",
		EntraSyncInterval:    time.Hour,
		StorageKind:          "file",
		StorageFileRoot:      "data/storage",
		StorageCapabilityKey: strings.Repeat("a", 64),
		StorageTransferTTL:   15 * time.Minute,
		ClientIPSource:       ClientIPSourceRemoteAddr,
	}
}

func TestConfigDefaultsAndPrefix(t *testing.T) {
	t.Setenv("WOODGATE_URL", "http://localhost:8080")
	t.Setenv("WOODGATE_DATABASE_URL", "postgres://woodgate:woodgate@localhost:5432/woodgate")
	t.Setenv("WOODGATE_STORAGE_CAPABILITY_KEY", strings.Repeat("a", 64))

	cfg, err := Load()
	if err != nil {
		t.Fatalf("Load: %v", err)
	}
	if cfg.Listen != ":8080" || cfg.LogLevel != "info" {
		t.Fatalf("defaults = listen %q log %q", cfg.Listen, cfg.LogLevel)
	}
	if cfg.OIDCRedirectURL != "http://localhost:8080/api/auth/sso/callback" {
		t.Fatalf("redirect URL = %q", cfg.OIDCRedirectURL)
	}
	if !cfg.SessionCookieSecure {
		t.Fatal("session cookie is not Secure by default")
	}
}

func TestConfigNormalizesOrigins(t *testing.T) {
	cfg := validConfig()
	cfg.ServerURL = " http://example.com/ "
	cfg.CORSAllowedOrigins = []string{"https://panel.example/", "https://panel.example"}
	cfg.Normalize()

	if cfg.ServerURL != "http://example.com" {
		t.Fatalf("ServerURL = %q", cfg.ServerURL)
	}
	if len(cfg.CORSAllowedOrigins) != 1 || cfg.CORSAllowedOrigins[0] != "https://panel.example" {
		t.Fatalf("CORSAllowedOrigins = %#v", cfg.CORSAllowedOrigins)
	}
}

func TestEntraConfiguration(t *testing.T) {
	const tenant = "c1c03682-1d6c-4973-9e2f-0c09f7308cce"
	for _, tc := range []struct {
		name, tenant, oidcID, oidcSecret, syncID, syncSecret string
		valid                                                bool
	}{
		{name: "disabled", valid: true},
		{name: "SSO against a synced directory", tenant: tenant, oidcID: "oidc", oidcSecret: "test", valid: true},
		{name: "sync only", tenant: tenant, syncID: "graph", syncSecret: "test", valid: true},
		{name: "separate app registrations", tenant: tenant, oidcID: "oidc", oidcSecret: "test", syncID: "graph", syncSecret: "test", valid: true},
		{name: "missing tenant", oidcID: "oidc", oidcSecret: "test"},
		{name: "tenant alone", tenant: tenant},
		{name: "ambiguous tenant", tenant: "common", oidcID: "oidc", oidcSecret: "test"},
		{name: "zero tenant", tenant: "00000000-0000-0000-0000-000000000000", syncID: "graph", syncSecret: "test"},
		{name: "missing sync secret", tenant: tenant, oidcID: "oidc", oidcSecret: "test", syncID: "graph"},
		{name: "missing sign-in secret", tenant: tenant, oidcID: "oidc", syncID: "graph", syncSecret: "test"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			cfg := validConfig()
			cfg.EntraTenantID = tc.tenant
			cfg.OIDCClientID, cfg.OIDCClientSecret = tc.oidcID, tc.oidcSecret
			cfg.EntraClientID, cfg.EntraClientSecret = tc.syncID, tc.syncSecret
			err := cfg.Validate()
			if (err == nil) != tc.valid {
				t.Fatalf("Validate() = %v, want valid %t", err, tc.valid)
			}
			if tc.valid && (cfg.OIDCEnabled() != (tc.oidcID != "") || cfg.EntraEnabled() != (tc.syncID != "")) {
				t.Fatalf("SSO = %t, sync = %t", cfg.OIDCEnabled(), cfg.EntraEnabled())
			}
		})
	}
}
