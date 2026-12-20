package configs

import "testing"

func TestLoadWithoutDotenv(t *testing.T) {
	t.Chdir(t.TempDir())
	t.Setenv("PORT", "")
	t.Setenv("SERVER_PORT", "")
	cfg, err := Load()
	if err != nil {
		t.Fatal(err)
	}
	if cfg.ListenPort() != "8443" {
		t.Fatalf("unexpected default port: %s", cfg.ListenPort())
	}
}

func TestPortPrecedence(t *testing.T) {
	t.Chdir(t.TempDir())
	t.Setenv("PORT", "9000")
	t.Setenv("SERVER_PORT", "8443")
	cfg, err := Load()
	if err != nil {
		t.Fatal(err)
	}
	if cfg.ListenPort() != "9000" {
		t.Fatalf("unexpected port: %s", cfg.ListenPort())
	}
}
