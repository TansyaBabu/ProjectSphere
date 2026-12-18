package config

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func set(t *testing.T, kv map[string]string) {
	t.Helper()
	t.Chdir(t.TempDir())
	for k, v := range kv {
		t.Setenv(k, v)
	}
}

func TestRequiredSettings(t *testing.T) {
	set(t, map[string]string{"DATABASE_URL": "", "JWT_SECRET": "short"})
	_, err := Load()
	if err == nil || !strings.Contains(err.Error(), "DATABASE_URL") || !strings.Contains(err.Error(), "JWT_SECRET") {
		t.Fatalf("both problems should be reported, got %v", err)
	}
}

func TestExampleSecretRefusedInProduction(t *testing.T) {
	set(t, map[string]string{"DATABASE_URL": "postgres://x", "JWT_SECRET": "change-me-" + strings.Repeat("x", 40), "APP_ENV": "production"})
	if _, err := Load(); err == nil {
		t.Fatal("the example secret must not start production")
	}
}

func TestEnvironmentWinsOverFile(t *testing.T) {
	set(t, map[string]string{"DATABASE_URL": "postgres://env", "JWT_SECRET": strings.Repeat("s", 40)})
	dir, _ := os.Getwd()
	if err := os.WriteFile(filepath.Join(dir, ".env"), []byte("# note\nDATABASE_URL=postgres://file\nPS_TEST_ONLY=\"1\"\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = os.Unsetenv("PS_TEST_ONLY") })
	c, err := Load()
	if err != nil || c.DatabaseURL != "postgres://env" || os.Getenv("PS_TEST_ONLY") != "1" {
		t.Fatalf("%+v %v", c, err)
	}
}
