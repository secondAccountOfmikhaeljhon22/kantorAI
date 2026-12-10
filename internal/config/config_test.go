package config

import (
	"net/url"
	"testing"
	"time"
)

func TestDBConfig_DSN(t *testing.T) {
	c := DBConfig{
		Host: "localhost", Port: "5432", User: "app", Password: "p@ss:w/rd",
		Name: "kantorai", SSLMode: "disable", TimeZone: "Asia/Jakarta", ConnectTimeout: 5 * time.Second,
	}
	u, err := url.Parse(c.DSN())
	if err != nil {
		t.Fatal(err)
	}
	if pw, _ := u.User.Password(); pw != "p@ss:w/rd" {
		t.Fatalf("password not preserved: %q", pw)
	}
	if u.Host != "localhost:5432" || u.Path != "/kantorai" {
		t.Fatalf("unexpected host/path: %s %s", u.Host, u.Path)
	}
	q := u.Query()
	if q.Get("sslmode") != "disable" || q.Get("timezone") != "Asia/Jakarta" || q.Get("connect_timeout") != "5" {
		t.Fatalf("unexpected query: %v", q)
	}
}

func TestLoad_DBEnv(t *testing.T) {
	t.Setenv("DB_HOST", "db")
	t.Setenv("DB_MAX_OPEN_CONNS", "50")
	t.Setenv("DB_AUTO_MIGRATE", "true")
	cfg := Load()
	if cfg.DB.Host != "db" || cfg.DB.MaxOpenConns != 50 || !cfg.DB.AutoMigrate {
		t.Fatalf("unexpected db config: %+v", cfg.DB)
	}
}
