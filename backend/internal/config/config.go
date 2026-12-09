package config

import (
	"bufio"
	"fmt"
	"log"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"time"
)

const EnvPrefix = "STUDY_SOCIAL_"

type Config struct {
	HTTPAddr      string
	DatabaseURL   string
	CookieName    string
	CookieDomain  string
	AllowedOrigin string
	SecureCookie  bool
	DBMaxConns    int32
	DBMinConns    int32
	DBMaxIdleTime time.Duration
}

func Load() (Config, error) {
	loadDotEnv()
	maxConns, err := envInt32("DB_MAX_CONNS", 20)
	if err != nil {
		return Config{}, err
	}
	minConns, err := envInt32("DB_MIN_CONNS", 1)
	if err != nil {
		return Config{}, err
	}
	maxIdleTime, err := time.ParseDuration(env("DB_MAX_CONN_IDLE_TIME", "5m"))
	if err != nil {
		return Config{}, fmt.Errorf("%sDB_MAX_CONN_IDLE_TIME: %w", EnvPrefix, err)
	}
	if maxConns < 1 {
		return Config{}, fmt.Errorf("%sDB_MAX_CONNS must be at least 1", EnvPrefix)
	}
	if minConns < 0 || minConns > maxConns {
		return Config{}, fmt.Errorf("%sDB_MIN_CONNS must be between 0 and %sDB_MAX_CONNS", EnvPrefix, EnvPrefix)
	}
	if maxIdleTime <= 0 {
		return Config{}, fmt.Errorf("%sDB_MAX_CONN_IDLE_TIME must be greater than 0", EnvPrefix)
	}
	secureCookie, err := envBool("SECURE_COOKIE", true)
	if err != nil {
		return Config{}, err
	}
	return Config{
		HTTPAddr:      env("HTTP_ADDR", ":8080"),
		DatabaseURL:   env("DATABASE_URL", "postgres://app:local_dev_password@localhost:5432/study_social?sslmode=disable"),
		CookieName:    env("COOKIE_NAME", "study_session"),
		CookieDomain:  env("COOKIE_DOMAIN", ""),
		AllowedOrigin: env("ALLOWED_ORIGIN", "http://localhost:5173"),
		SecureCookie:  secureCookie,
		DBMaxConns:    maxConns,
		DBMinConns:    minConns,
		DBMaxIdleTime: maxIdleTime,
	}, nil
}

func envBool(key string, defaultValue bool) (bool, error) {
	raw := env(key, strconv.FormatBool(defaultValue))
	value, err := strconv.ParseBool(raw)
	if err != nil {
		return false, fmt.Errorf("%s%s must be true or false: %w", EnvPrefix, key, err)
	}
	return value, nil
}

func loadDotEnv() {
	f, err := os.Open(filepath.Join("..", ".env"))
	if err != nil {
		return
	}
	defer f.Close()
	sc := bufio.NewScanner(f)
	for sc.Scan() {
		line := strings.TrimSpace(sc.Text())
		if line == "" || strings.HasPrefix(line, "#") {
			continue
		}
		pair := strings.SplitN(line, "=", 2)
		if len(pair) != 2 {
			continue
		}
		k, v := strings.TrimSpace(pair[0]), strings.TrimSpace(pair[1])
		if _, ok := os.LookupEnv(k); !ok && k != "" {
			_ = os.Setenv(k, strings.Trim(v, "\"'"))
		}
	}
	if err := sc.Err(); err != nil {
		log.Printf("could not read local environment file: %v", err)
	}
}

func env(k, d string) string {
	k = EnvPrefix + k
	if v := os.Getenv(k); v != "" {
		return v
	}
	return d
}

func envInt32(key string, defaultValue int32) (int32, error) {
	raw := env(key, strconv.FormatInt(int64(defaultValue), 10))
	value, err := strconv.ParseInt(raw, 10, 32)
	if err != nil {
		return 0, fmt.Errorf("%s%s must be an integer: %w", EnvPrefix, key, err)
	}
	return int32(value), nil
}
