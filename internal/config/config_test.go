package config

import "testing"

func TestResolveSelectedProfile_DefaultProfile(t *testing.T) {
	cfg := File{
		DefaultProfile: "prod",
		Profiles: map[string]Profile{
			"prod": {Endpoint: "prod.example.com"},
			"dev":  {Endpoint: "dev.example.com"},
		},
	}

	selected, err := ResolveSelectedProfile(cfg, "")
	if err != nil {
		t.Fatalf("ResolveSelectedProfile: %v", err)
	}
	if selected.Name != "prod" {
		t.Fatalf("expected prod, got %q", selected.Name)
	}
	if selected.Profile.Engine != "auto" {
		t.Fatalf("expected normalized engine auto, got %q", selected.Profile.Engine)
	}
}

func TestResolveEndpoint_FallbacksToOpenSearchEnv(t *testing.T) {
	t.Setenv("OPENSEARCH_ENDPOINT", "os.example.com")
	selected := SelectedProfile{Name: "prod", Profile: Profile{Endpoint: "profile.example.com"}}

	endpoint := ResolveEndpoint("", selected)
	if endpoint != "os.example.com" {
		t.Fatalf("expected opensearch env endpoint, got %q", endpoint)
	}
}

func TestResolveAuth_FallbacksToOpenSearchEnv(t *testing.T) {
	t.Setenv("OPENSEARCH_USERNAME", "extract")
	t.Setenv("OPENSEARCH_PASSWORD", "secret")

	auth := ResolveAuth(SelectedProfile{})
	if auth.Type != "basic" {
		t.Fatalf("expected basic auth, got %q", auth.Type)
	}
	if auth.Username != "extract" || auth.Password != "secret" {
		t.Fatalf("unexpected auth resolution: %+v", auth)
	}
}

func TestResolveAuth_ProfileEnvReferencesWin(t *testing.T) {
	t.Setenv("MY_ESQ_USER", "profile-user")
	t.Setenv("MY_ESQ_PASS", "profile-pass")
	t.Setenv("OPENSEARCH_USERNAME", "fallback-user")
	t.Setenv("OPENSEARCH_PASSWORD", "fallback-pass")

	selected := SelectedProfile{Profile: Profile{Auth: Auth{UsernameEnv: "MY_ESQ_USER", PasswordEnv: "MY_ESQ_PASS"}}}
	auth := ResolveAuth(selected)
	if auth.Username != "profile-user" || auth.Password != "profile-pass" {
		t.Fatalf("expected profile env auth, got %+v", auth)
	}
}

func TestProfileRedacted(t *testing.T) {
	profile := Profile{
		Engine:   "opensearch",
		Endpoint: "https://search.example.com",
		Auth: Auth{
			Type:           "basic",
			Username:       "alice",
			Password:       "super-secret-pass",
			Token:          "super-secret-token",
			APIKey:         "id:super-secret-key",
			HeaderName:     "X-API-Key",
			HeaderValue:    "super-secret-header",
			PasswordEnv:    "MY_PASS",
			TokenEnv:       "MY_TOKEN",
			APIKeyEnv:      "MY_API_KEY",
			HeaderValueEnv: "MY_HEADER",
		},
	}

	redacted := profile.Redacted()

	if redacted.Auth.Password != "[redacted]" || redacted.Auth.Token != "[redacted]" ||
		redacted.Auth.APIKey != "[redacted]" || redacted.Auth.HeaderValue != "[redacted]" {
		t.Fatalf("expected all secret fields redacted, got %+v", redacted.Auth)
	}
	if redacted.Auth.Username != "alice" || redacted.Auth.HeaderName != "X-API-Key" ||
		redacted.Auth.PasswordEnv != "MY_PASS" || redacted.Auth.TokenEnv != "MY_TOKEN" {
		t.Fatalf("expected non-secret fields preserved, got %+v", redacted.Auth)
	}
	if profile.Auth.Password != "super-secret-pass" {
		t.Fatalf("expected original profile unchanged, got %+v", profile.Auth)
	}

	empty := Profile{Auth: Auth{Type: "basic", Username: "bob"}}.Redacted()
	if empty.Auth.Password != "" || empty.Auth.Token != "" || empty.Auth.APIKey != "" || empty.Auth.HeaderValue != "" {
		t.Fatalf("expected empty secret fields to remain empty, got %+v", empty.Auth)
	}
}
