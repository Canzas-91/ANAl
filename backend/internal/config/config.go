package config

import (
	"fmt"
	"net"
	"net/url"
	"os"
	"strconv"
	"strings"
)

type Config struct {
	Address       string
	Origin        string
	SecureCookies bool
	TrustGateway  bool
	DatabaseURL   string
	DBMaxConns    int32
}

func Load(migrate bool) (Config, error) {
	cfg := Config{Address: env("LISTEN_ADDR", ":8081")}
	mode := env("APP_ENV", "production")
	if mode != "production" && mode != "development" {
		return cfg, fmt.Errorf("APP_ENV must be production or development")
	}
	cfg.SecureCookies = mode == "production"
	cfg.Origin = env("APP_ORIGIN", "")
	if !migrate {
		origin, err := url.Parse(cfg.Origin)
		if err != nil || origin.Hostname() == "" || origin.User != nil ||
			origin.RawQuery != "" || origin.ForceQuery || origin.Fragment != "" ||
			cfg.Origin != origin.Scheme+"://"+origin.Host {
			return cfg, fmt.Errorf("APP_ORIGIN must be an exact browser origin")
		}
		host := origin.Hostname()
		ip := net.ParseIP(host)
		loopback := host == "localhost" || (ip != nil && ip.IsLoopback())
		if origin.Scheme != "https" && (cfg.SecureCookies || origin.Scheme != "http" || !loopback) {
			return cfg, fmt.Errorf("only loopback development may use an HTTP origin")
		}
	}
	var err error
	cfg.TrustGateway, err = strconv.ParseBool(env("TRUST_GATEWAY", "false"))
	if err != nil {
		return cfg, fmt.Errorf("invalid TRUST_GATEWAY")
	}
	maxConns, err := strconv.ParseInt(env("DB_MAX_CONNS", "10"), 10, 32)
	if err != nil || maxConns < 1 || maxConns > 50 {
		return cfg, fmt.Errorf("DB_MAX_CONNS must be between 1 and 50")
	}
	cfg.DBMaxConns = int32(maxConns)
	cfg.DatabaseURL, err = databaseURL(cfg.SecureCookies, migrate)
	return cfg, err
}

func databaseURL(secure, migrate bool) (string, error) {
	user := env("DB_USER", "autoeda_app")
	if migrate {
		user = env("DB_USER", "autoeda_owner")
	}
	path := os.Getenv("DB_PASSWORD_FILE")
	if path == "" {
		return "", fmt.Errorf("DB_PASSWORD_FILE is required")
	}
	content, err := os.ReadFile(path)
	if err != nil {
		return "", fmt.Errorf("cannot read database password file: %w", err)
	}
	password := strings.TrimRight(string(content), "\r\n")
	if len(password) < 16 || len(password) > 1024 {
		return "", fmt.Errorf("database password length must be 16 to 1024 bytes")
	}
	sslMode := env("DB_SSLMODE", "verify-full")
	if secure && sslMode != "verify-full" {
		return "", fmt.Errorf("production requires DB_SSLMODE=verify-full")
	}
	if sslMode != "disable" && sslMode != "verify-full" {
		return "", fmt.Errorf("unsupported DB_SSLMODE")
	}
	hosts := strings.Split(env("DB_HOST", "db"), ",")
	if len(hosts) > 2 {
		return "", fmt.Errorf("DB_HOST accepts one or two comma-separated hosts")
	}
	for i, host := range hosts {
		host = strings.TrimSpace(host)
		if host == "" || strings.ContainsAny(host, "/\\@?#[] \t\n\r") ||
			(strings.Contains(host, ":") && net.ParseIP(host) == nil) {
			return "", fmt.Errorf("invalid DB_HOST")
		}
		hosts[i] = host
	}
	port := env("DB_PORT", "5432")
	portNumber, err := strconv.ParseUint(port, 10, 16)
	if err != nil || portNumber == 0 {
		return "", fmt.Errorf("invalid DB_PORT")
	}
	params := url.Values{
		"host": {strings.Join(hosts, ",")}, "port": {port},
		"sslmode": {sslMode}, "connect_timeout": {"1"},
		"target_session_attrs": {"read-write"},
	}
	if sslMode == "verify-full" {
		if path := os.Getenv("DB_SSLROOTCERT"); path != "" {
			params.Set("sslrootcert", path)
		}
	}
	dsn := url.URL{
		Scheme: "postgres", User: url.UserPassword(user, password),
		Host: net.JoinHostPort(hosts[0], port),
		Path: "/" + env("DB_NAME", "autoeda"), RawQuery: params.Encode(),
	}
	return dsn.String(), nil
}

func env(key, fallback string) string {
	if value := os.Getenv(key); value != "" {
		return value
	}
	return fallback
}
