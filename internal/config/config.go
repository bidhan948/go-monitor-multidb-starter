package config

import (
	"fmt"
	"os"
	"strconv"
	"strings"
	"time"

	"github.com/joho/godotenv"
)

type DBConfig struct {
	Service  string
	DSN      string
	Host     string
	Port     string
	User     string
	Pass     string
	Name     string
	SSLMode  string
	MaxConns int32
}

type AppConfig struct {
	Services []string
	DBs      map[string]DBConfig
	HTTPAddr string
	ReadTO   time.Duration
	WriteTO  time.Duration
	IdleTO   time.Duration
}

func Load() (AppConfig, error) {
	_ = godotenv.Load()

	cfg := AppConfig{DBs: map[string]DBConfig{}}

	servicesCSV := getEnv("SERVICES", "")
	if servicesCSV == "" {
		return cfg, fmt.Errorf("SERVICES env is required (e.g. UM,LAB,PA)")
	}
	services := splitAndTrim(servicesCSV)
	cfg.Services = services

	for _, svc := range services {
		key := strings.ToUpper(strings.TrimSpace(svc))
		db := DBConfig{Service: key}

		// Prefer DSN if provided
		db.DSN = getEnv(key+"_DB_DSN", "")

		if db.DSN == "" {
			db.Host = getEnv(key+"_DB_HOST", "127.0.0.1")
			db.Port = getEnv(key+"_DB_PORT", "5432")
			db.User = getEnv(key+"_DB_USER", "postgres")
			db.Pass = getEnv(key+"_DB_PASS", "")
			db.Name = getEnv(key+"_DB_NAME", key+"_db")
			db.SSLMode = getEnv(key+"_DB_SSLMODE", "disable")
			if db.Host == "" || db.Port == "" || db.User == "" || db.Name == "" {
				return cfg, fmt.Errorf("incomplete DB env for %s; set %s_DB_HOST, _PORT, _USER, _NAME or %s_DB_DSN", key, key, key)
			}
		} else {
			if !strings.HasPrefix(db.DSN, "postgres://") && !strings.HasPrefix(db.DSN, "postgresql://") {
				return cfg, fmt.Errorf("%s_DB_DSN must start with postgres:// or postgresql://", key)
			}
		}

		mc := getEnv(key+"_DB_MAX_CONNS", "10")
		mci, _ := strconv.Atoi(mc)
		db.MaxConns = int32(mci)

		cfg.DBs[key] = db
	}

	cfg.HTTPAddr = getEnv("HTTP_ADDR", "0.0.0.0:8080")
	cfg.ReadTO = getEnvDuration("READ_TIMEOUT", 10*time.Second)
	cfg.WriteTO = getEnvDuration("WRITE_TIMEOUT", 10*time.Second)
	cfg.IdleTO = getEnvDuration("IDLE_TIMEOUT", 60*time.Second)

	return cfg, nil
}

func DSNFromParts(db DBConfig) string {
	return fmt.Sprintf("postgresql://%s:%s@%s:%s/%s?sslmode=%s",
		db.User, db.Pass, db.Host, db.Port, db.Name, db.SSLMode)
}

func getEnv(key, def string) string {
	if v := os.Getenv(key); v != "" {
		return v
	}
	return def
}

func getEnvDuration(key string, def time.Duration) time.Duration {
	if v := os.Getenv(key); v != "" {
		if d, err := time.ParseDuration(v); err == nil {
			return d
		}
	}
	return def
}

func splitAndTrim(csv string) []string {
	parts := strings.Split(csv, ",")
	out := make([]string, 0, len(parts))
	for _, p := range parts {
		p = strings.TrimSpace(p)
		if p != "" {
			out = append(out, p)
		}
	}
	return out
}
