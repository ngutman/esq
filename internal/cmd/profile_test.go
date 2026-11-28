package cmd

import (
	"context"
	"io"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/ngutman/esq/internal/outfmt"
)

func TestProfileShowCmd_RedactsSecrets(t *testing.T) {
	cfgPath := filepath.Join(t.TempDir(), "config.yaml")
	cfgYAML := `default_profile: prod
profiles:
  prod:
    engine: opensearch
    endpoint: https://search.example.com
    auth:
      type: basic
      username: alice
      password: my-plaintext-password
      token: my-plaintext-token
      api_key: id:my-plaintext-apikey
      header_name: X-Secret
      header_value: my-plaintext-header
      password_env: ESQ_PASS_VAR
`
	if err := os.WriteFile(cfgPath, []byte(cfgYAML), 0o600); err != nil {
		t.Fatalf("WriteFile: %v", err)
	}
	t.Setenv("ESQ_CONFIG", cfgPath)

	for _, tc := range []struct {
		name string
		mode outfmt.Mode
	}{
		{name: "human", mode: outfmt.Mode{}},
		{name: "json", mode: outfmt.Mode{JSON: true}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			origStdout := os.Stdout
			r, w, err := os.Pipe()
			if err != nil {
				t.Fatalf("Pipe: %v", err)
			}
			os.Stdout = w

			ctx := outfmt.WithMode(context.Background(), tc.mode)
			cmd := &ProfileShowCmd{Name: "prod"}
			runErr := cmd.Run(ctx, &RootFlags{})

			_ = w.Close()
			os.Stdout = origStdout
			outputBytes, readErr := io.ReadAll(r)
			_ = r.Close()

			if runErr != nil {
				t.Fatalf("ProfileShowCmd.Run: %v", runErr)
			}
			if readErr != nil {
				t.Fatalf("ReadAll: %v", readErr)
			}
			out := string(outputBytes)
			for _, secret := range []string{
				"my-plaintext-password",
				"my-plaintext-token",
				"my-plaintext-apikey",
				"my-plaintext-header",
			} {
				if strings.Contains(out, secret) {
					t.Fatalf("output leaked secret %q:\n%s", secret, out)
				}
			}
			if !strings.Contains(out, "[redacted]") {
				t.Fatalf("expected [redacted] in output:\n%s", out)
			}
			if !strings.Contains(out, "alice") || !strings.Contains(out, "ESQ_PASS_VAR") {
				t.Fatalf("expected non-secret fields in output:\n%s", out)
			}
		})
	}
}
