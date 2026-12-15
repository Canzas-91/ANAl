package main

import (
	"context"
	"errors"
	"fmt"
	"log/slog"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"autoeda.local/backend/internal/config"
	"autoeda.local/backend/internal/httpapi"
	"autoeda.local/backend/internal/store"
)

func main() {
	log := slog.New(slog.NewJSONHandler(os.Stdout, nil))
	if err := run(log); err != nil {
		log.Error("autoeda stopped", "error", err.Error())
		os.Exit(1)
	}
}

func run(log *slog.Logger) error {
	command := "serve"
	if len(os.Args) > 1 {
		command = os.Args[1]
	}
	if command == "healthcheck" {
		client := &http.Client{Timeout: 2 * time.Second}
		address := "http://127.0.0.1:8081/livez"
		if len(os.Args) > 2 {
			address = os.Args[2]
		}
		res, err := client.Get(address)
		if err != nil {
			return err
		}
		defer res.Body.Close()
		if res.StatusCode != 200 {
			return fmt.Errorf("health endpoint returned %d", res.StatusCode)
		}
		return nil
	}
	if command != "serve" && command != "migrate" {
		return fmt.Errorf("expected serve, migrate or healthcheck")
	}
	cfg, err := config.Load(command == "migrate")
	if err != nil {
		return err
	}
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()
	db, err := store.Open(ctx, cfg.DatabaseURL, cfg.DBMaxConns, command == "migrate")
	if err != nil {
		return err
	}
	defer db.Close()
	if command == "migrate" {
		return migrate(ctx, db, log)
	}
	return serve(ctx, cfg, db, log)
}

func migrate(ctx context.Context, db *store.Postgres, log *slog.Logger) error {
	for attempt := 1; attempt <= 8; attempt++ {
		attemptCtx, cancel := context.WithTimeout(ctx, 10*time.Second)
		err := db.Migrate(attemptCtx)
		cancel()
		if err == nil {
			log.Info("database migrations applied")
			return nil
		}
		log.Warn("migration attempt failed", "attempt", attempt)
		if attempt == 8 {
			return fmt.Errorf("database migrations failed after %d attempts", attempt)
		}
		timer := time.NewTimer(min(time.Duration(attempt), 5) * time.Second)
		select {
		case <-ctx.Done():
			timer.Stop()
			return ctx.Err()
		case <-timer.C:
		}
	}
	return nil
}

func serve(ctx context.Context, cfg config.Config, db *store.Postgres, log *slog.Logger) error {
	server := &http.Server{
		Addr: cfg.Address, Handler: httpapi.New(db, cfg, log),
		ReadHeaderTimeout: 5 * time.Second, ReadTimeout: 20 * time.Second,
		WriteTimeout: 45 * time.Second, IdleTimeout: 60 * time.Second, MaxHeaderBytes: 16 * 1024,
	}
	go cleanup(ctx, db, log)
	serverError := make(chan error, 1)
	go func() { serverError <- server.ListenAndServe() }()
	log.Info("API listening", "address", cfg.Address)
	select {
	case err := <-serverError:
		return err
	case <-ctx.Done():
		shutdown, cancel := context.WithTimeout(context.Background(), 28*time.Second)
		defer cancel()
		err := server.Shutdown(shutdown)
		if err != nil {
			_ = server.Close()
			return err
		}
		if err := <-serverError; !errors.Is(err, http.ErrServerClosed) {
			return err
		}
		return nil
	}
}

func cleanup(ctx context.Context, db *store.Postgres, log *slog.Logger) {
	ticker := time.NewTicker(5 * time.Minute)
	defer ticker.Stop()
	for {
		select {
		case <-ctx.Done():
			return
		case <-ticker.C:
			query, cancel := context.WithTimeout(ctx, 4*time.Second)
			if err := db.Cleanup(query); err != nil {
				log.Warn("database cleanup deferred")
			}
			cancel()
		}
	}
}
