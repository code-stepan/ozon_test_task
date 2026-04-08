package config

import (
	"flag"
	"testing"
)

func helperLoadConfig(t *testing.T, args []string) (*Config, error) {
	t.Helper()
	fs := flag.NewFlagSet("test", flag.ContinueOnError)
	return LoadConfigFromSet(fs, args)
}

func TestLoadConfig_Defaults(t *testing.T) {
	cfg, err := helperLoadConfig(t, nil)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if cfg.StorageType != "memory" {
		t.Errorf("expected storage-type 'memory', got '%s'", cfg.StorageType)
	}
	if cfg.HTTPPort != "8080" {
		t.Errorf("expected http-port '8080', got '%s'", cfg.HTTPPort)
	}
	if cfg.DBHost != "localhost" {
		t.Errorf("expected db-host 'localhost', got '%s'", cfg.DBHost)
	}
	if cfg.DBPort != "5432" {
		t.Errorf("expected db-port '5432', got '%s'", cfg.DBPort)
	}
	if cfg.DBName != "ozon_posts" {
		t.Errorf("expected db-name 'ozon_posts', got '%s'", cfg.DBName)
	}
}

func TestLoadConfig_InvalidStorageType(t *testing.T) {
	_, err := helperLoadConfig(t, []string{"-storage-type=redis"})
	if err == nil {
		t.Fatal("expected error, got nil")
	}
	if err.Error() != "invalid storage-type: redis (must be 'memory' or 'postgres')" {
		t.Errorf("unexpected error message: %v", err)
	}
}

func TestLoadConfig_EmptyPort(t *testing.T) {
	_, err := helperLoadConfig(t, []string{"-http-port="})
	if err == nil {
		t.Fatal("expected error, got nil")
	}
}

func TestLoadConfig_InvalidPort(t *testing.T) {
	_, err := helperLoadConfig(t, []string{"-http-port=abc"})
	if err == nil {
		t.Fatal("expected error, got nil")
	}
}

func TestLoadConfig_PortOutOfRange(t *testing.T) {
	_, err := helperLoadConfig(t, []string{"-http-port=99999"})
	if err == nil {
		t.Fatal("expected error, got nil")
	}
}

func TestLoadConfig_PortZero(t *testing.T) {
	_, err := helperLoadConfig(t, []string{"-http-port=0"})
	if err == nil {
		t.Fatal("expected error, got nil")
	}
}

func TestLoadConfig_CustomValues(t *testing.T) {
	cfg, err := helperLoadConfig(t, []string{
		"-storage-type=postgres",
		"-http-port=9090",
		"-db-host=db.example.com",
		"-db-port=5433",
		"-db-user=testuser",
		"-db-password=testpass",
		"-db-name=testdb",
	})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if cfg.StorageType != "postgres" {
		t.Errorf("expected storage-type 'postgres', got '%s'", cfg.StorageType)
	}
	if cfg.HTTPPort != "9090" {
		t.Errorf("expected http-port '9090', got '%s'", cfg.HTTPPort)
	}
	if cfg.DBHost != "db.example.com" {
		t.Errorf("expected db-host 'db.example.com', got '%s'", cfg.DBHost)
	}
	if cfg.DBPort != "5433" {
		t.Errorf("expected db-port '5433', got '%s'", cfg.DBPort)
	}
	if cfg.DBUser != "testuser" {
		t.Errorf("expected db-user 'testuser', got '%s'", cfg.DBUser)
	}
	if cfg.DBPassword != "testpass" {
		t.Errorf("expected db-password 'testpass', got '%s'", cfg.DBPassword)
	}
	if cfg.DBName != "testdb" {
		t.Errorf("expected db-name 'testdb', got '%s'", cfg.DBName)
	}
}
