package store

import (
	"context"
	"errors"
	"fmt"
	"os"
	"strings"
	"testing"
	"time"

	"autoeda.local/backend/internal/auth"
	"autoeda.local/backend/internal/config"
	"github.com/jackc/pgx/v5/pgxpool"
)

// This suite writes fixtures only when run against the disposable restore database.
func integrationStore(t *testing.T) (*Postgres, *Postgres) {
	t.Helper()
	if os.Getenv("AUTOEDA_TEST_PG") != "1" {
		t.Skip("run scripts/verify-restore.sh --go-tests for the PostgreSQL tests")
	}
	current, err := config.Load(true)
	if err != nil {
		t.Fatal(err)
	}
	owner, err := Open(t.Context(), current.DatabaseURL, 4, true)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(owner.Close)
	if err := owner.Migrate(t.Context()); err != nil {
		t.Fatal(err)
	}
	appConfig, err := pgxpool.ParseConfig(current.DatabaseURL)
	if err != nil {
		t.Fatal("invalid app test database configuration")
	}
	password, err := os.ReadFile("/run/secrets/db_app_password")
	if err != nil {
		t.Fatal(err)
	}
	appConfig.ConnConfig.User = "autoeda_app"
	appConfig.ConnConfig.Password = strings.TrimRight(string(password), "\r\n")
	appConfig.ConnConfig.RuntimeParams["application_name"] = "autoeda-store-test"
	appConfig.ConnConfig.RuntimeParams["statement_timeout"] = "5000"
	appConfig.MaxConns = 3
	appPool, err := pgxpool.NewWithConfig(t.Context(), appConfig)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(appPool.Close)
	return &Postgres{pool: appPool}, owner
}

func TestPostgresSessionExpiryAndConcurrentRevocation(t *testing.T) {
	app, owner := integrationStore(t)
	ctx := t.Context()
	token := auth.NewToken()
	user, err := app.Register(ctx, auth.User{Name: "Initial", Email: "test-" + randomEmailPart() + "@example.test", Role: "Студент"},
		"synthetic test hash", token.Hash(), nil)
	if err != nil {
		t.Fatal(err)
	}
	input := auth.Profile{Name: "Updated", Role: "Студент"}

	if _, err := owner.pool.Exec(ctx, "UPDATE autoeda.sessions SET idle_expires_at = now() - interval '1 second' WHERE token_hash = $1", token.Hash()); err != nil {
		t.Fatal(err)
	}
	if _, err := app.SessionUser(ctx, token.Hash()); !errors.Is(err, auth.ErrMissing) {
		t.Fatalf("expired session check: %v", err)
	}
	if _, err := app.UpdateProfile(ctx, token.Hash(), input); !errors.Is(err, auth.ErrMissing) {
		t.Fatalf("expired session write: %v", err)
	}
	second := auth.NewToken()
	if err := app.RotateSession(ctx, user.ID, second.Hash(), nil, []byte{}); err != nil {
		t.Fatal(err)
	}
	if _, err := owner.pool.Exec(ctx, "UPDATE autoeda.sessions SET absolute_expires_at = now() - interval '1 second' WHERE token_hash = $1", second.Hash()); err != nil {
		t.Fatal(err)
	}
	if _, err := app.UpdateProfile(ctx, second.Hash(), input); !errors.Is(err, auth.ErrMissing) {
		t.Fatalf("absolute expiry write: %v", err)
	}
	third := auth.NewToken()
	if err := app.RotateSession(ctx, user.ID, third.Hash(), nil, []byte{}); err != nil {
		t.Fatal(err)
	}
	tx, err := owner.pool.Begin(ctx)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = tx.Rollback(context.Background()) })
	if _, err := tx.Exec(ctx, "DELETE FROM autoeda.sessions WHERE token_hash = $1", third.Hash()); err != nil {
		t.Fatal(err)
	}
	result := make(chan error, 1)
	go func() {
		_, err := app.UpdateProfile(ctx, third.Hash(), input)
		result <- err
	}()
	waitProfileRowLock(t, owner)
	if err := tx.Commit(ctx); err != nil {
		t.Fatal(err)
	}
	select {
	case err := <-result:
		if !errors.Is(err, auth.ErrMissing) {
			t.Fatalf("concurrent update after revoke: %v", err)
		}
	case <-time.After(5 * time.Second):
		t.Fatal("profile update did not finish")
	}
	persisted, _, err := app.ByEmail(ctx, user.Email)
	if err != nil || persisted.Name != "Initial" {
		t.Fatalf("revoked session changed the profile: %#v, %v", persisted, err)
	}
}

func waitProfileRowLock(t *testing.T, owner *Postgres) {
	t.Helper()
	ctx, cancel := context.WithTimeout(t.Context(), 3*time.Second)
	defer cancel()
	ticker := time.NewTicker(20 * time.Millisecond)
	defer ticker.Stop()
	for {
		var blocked bool
		err := owner.pool.QueryRow(ctx, `
			SELECT EXISTS (SELECT 1 FROM pg_stat_activity
				WHERE application_name = 'autoeda-store-test' AND wait_event_type = 'Lock'
				AND query LIKE '%WITH active AS MATERIALIZED%')
		`).Scan(&blocked)
		if err != nil {
			t.Fatal(err)
		}
		if blocked {
			return
		}
		select {
		case <-ctx.Done():
			t.Fatal("profile update did not wait for the session row lock")
		case <-ticker.C:
		}
	}
}

func TestPostgresFailureCooldownAndActualWindow(t *testing.T) {
	app, owner := integrationStore(t)
	ctx := t.Context()
	key := auth.NewToken().Hash()
	for range 4 {
		if err := app.RecordLoginFailure(ctx, key); err != nil {
			t.Fatal(err)
		}
	}
	if wait, err := app.LoginRetryAfter(ctx, key); err != nil || wait != 0 {
		t.Fatalf("early cooldown: %v, %v", wait, err)
	}
	if err := app.RecordLoginFailure(ctx, key); err != nil {
		t.Fatal(err)
	}
	if wait, err := app.LoginRetryAfter(ctx, key); err != nil || wait < 13*time.Second || wait > 15*time.Second {
		t.Fatalf("unexpected cooldown: %v, %v", wait, err)
	}
	if _, err := owner.pool.Exec(ctx, "UPDATE autoeda.login_failures SET blocked_until = now() - interval '1 second' WHERE key = $1", key); err != nil {
		t.Fatal(err)
	}
	if err := app.RecordLoginFailure(ctx, key); err != nil {
		t.Fatal(err)
	}
	if wait, err := app.LoginRetryAfter(ctx, key); err != nil || wait < 28*time.Second || wait > 30*time.Second {
		t.Fatalf("unexpected progressive cooldown: %v, %v", wait, err)
	}

	token := auth.NewToken()
	user, err := app.Register(ctx, auth.User{Name: "Cooldown", Email: "test-" + randomEmailPart() + "@example.test", Role: "Студент"},
		"synthetic test hash", token.Hash(), nil)
	if err != nil {
		t.Fatal(err)
	}
	if err := app.RotateSession(ctx, user.ID, auth.NewToken().Hash(), token.Hash(), key); err != nil {
		t.Fatal(err)
	}
	if wait, err := app.LoginRetryAfter(ctx, key); err != nil || wait != 0 {
		t.Fatalf("cooldown was not cleared: %v, %v", wait, err)
	}
	value := randomEmailPart()
	if wait, err := app.Allow(ctx, "test", value, 1, 21*time.Second); err != nil || wait != 0 {
		t.Fatalf("initial rate limit: %v, %v", wait, err)
	}
	if wait, err := app.Allow(ctx, "test", value, 1, 21*time.Second); err != nil || wait < 19*time.Second || wait > 21*time.Second {
		t.Fatalf("unexpected retry window: %v, %v", wait, err)
	}
}

func randomEmailPart() string {
	return fmt.Sprintf("%x", auth.NewToken().Hash()[:12])
}
