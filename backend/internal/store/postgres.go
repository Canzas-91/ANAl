package store

import (
	"context"
	"embed"
	"errors"
	"fmt"
	"io"
	"net"

	"autoeda.local/backend/internal/auth"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"
	"github.com/jackc/pgx/v5/pgxpool"
)

//go:embed migrations/*.sql
var migrations embed.FS

type Postgres struct {
	pool *pgxpool.Pool
}

func Open(ctx context.Context, dsn string, maxConns int32, migrate bool) (*Postgres, error) {
	cfg, err := pgxpool.ParseConfig(dsn)
	if err != nil {
		return nil, errors.New("invalid database configuration")
	}
	cfg.MaxConns = maxConns
	cfg.ConnConfig.RuntimeParams["application_name"] = "autoeda-api"
	cfg.ConnConfig.RuntimeParams["statement_timeout"] = "4000"
	if migrate {
		cfg.ConnConfig.RuntimeParams["application_name"] = "autoeda-migrate"
		cfg.ConnConfig.RuntimeParams["statement_timeout"] = "30000"
	}
	pool, err := pgxpool.NewWithConfig(ctx, cfg)
	if err != nil {
		return nil, err
	}
	return &Postgres{pool: pool}, nil
}

func (p *Postgres) Close() { p.pool.Close() }

func (p *Postgres) Ready(ctx context.Context) error {
	var ready bool
	err := p.pool.QueryRow(ctx, `
		SELECT NOT pg_is_in_recovery()
			AND NOT EXISTS (SELECT 1 FROM autoeda.users WHERE false)
			AND NOT EXISTS (SELECT 1 FROM autoeda.sessions WHERE false)
			AND NOT EXISTS (SELECT 1 FROM autoeda.rate_limits WHERE false)
			AND NOT EXISTS (SELECT 1 FROM autoeda.login_failures WHERE false)
	`).Scan(&ready)
	if err == nil && !ready {
		return errors.New("database is read-only")
	}
	return err
}

func (p *Postgres) Migrate(ctx context.Context) error {
	files, err := migrations.ReadDir("migrations")
	if err != nil {
		return err
	}
	return pgx.BeginFunc(ctx, p.pool, func(tx pgx.Tx) error {
		if _, err := tx.Exec(ctx, "SELECT pg_advisory_xact_lock(724313452)"); err != nil {
			return err
		}
		if _, err := tx.Exec(ctx, `
			CREATE SCHEMA IF NOT EXISTS autoeda;
			CREATE TABLE IF NOT EXISTS autoeda.schema_migrations (
				version text PRIMARY KEY, applied_at timestamptz NOT NULL DEFAULT now()
			)`); err != nil {
			return err
		}
		for _, file := range files {
			var applied bool
			if err := tx.QueryRow(ctx, `
				SELECT EXISTS (SELECT 1 FROM autoeda.schema_migrations WHERE version = $1)
			`, file.Name()).Scan(&applied); err != nil {
				return err
			}
			if applied {
				continue
			}
			sql, err := migrations.ReadFile("migrations/" + file.Name())
			if err != nil {
				return err
			}
			if _, err := tx.Exec(ctx, string(sql)); err != nil {
				return fmt.Errorf("migration %s: %w", file.Name(), err)
			}
			if _, err := tx.Exec(ctx, "INSERT INTO autoeda.schema_migrations(version) VALUES ($1)", file.Name()); err != nil {
				return err
			}
		}
		return nil
	})
}

func (p *Postgres) Register(ctx context.Context, user auth.User, passwordHash string, hash, previous []byte) (auth.User, error) {
	err := pgx.BeginFunc(ctx, p.pool, func(tx pgx.Tx) error {
		err := tx.QueryRow(ctx, `
			INSERT INTO autoeda.users (name, email, password_hash, occupation)
			VALUES ($1, $2, $3, $4) RETURNING id
		`, user.Name, user.Email, passwordHash, user.Role).Scan(&user.ID)
		if err != nil {
			var pgErr *pgconn.PgError
			if errors.As(err, &pgErr) && pgErr.Code == "23505" && pgErr.ConstraintName == "users_email_key" {
				return auth.ErrDuplicate
			}
			return err
		}
		return rotate(ctx, tx, user.ID, hash, previous)
	})
	return user, err
}

func (p *Postgres) ByEmail(ctx context.Context, email string) (auth.User, string, error) {
	var user auth.User
	var hash string
	err := p.pool.QueryRow(ctx, `
		SELECT id, name, email, company, occupation, bio, password_hash
		FROM autoeda.users WHERE email = $1
	`, email).Scan(&user.ID, &user.Name, &user.Email, &user.Company, &user.Role, &user.Bio, &hash)
	return user, hash, recordError(err)
}

func (p *Postgres) RotateSession(ctx context.Context, userID string, hash, previous, failureKey []byte) error {
	return pgx.BeginFunc(ctx, p.pool, func(tx pgx.Tx) error {
		if err := rotate(ctx, tx, userID, hash, previous); err != nil {
			return err
		}
		_, err := tx.Exec(ctx, "DELETE FROM autoeda.login_failures WHERE key = $1", failureKey)
		return err
	})
}

func rotate(ctx context.Context, tx pgx.Tx, userID string, hash, previous []byte) error {
	if _, err := tx.Exec(ctx, "INSERT INTO autoeda.sessions (token_hash, user_id) VALUES ($1, $2)", hash, userID); err != nil {
		return err
	}
	if len(previous) == 0 {
		return nil
	}
	_, err := tx.Exec(ctx, "DELETE FROM autoeda.sessions WHERE token_hash = $1", previous)
	return err
}

func (p *Postgres) SessionUser(ctx context.Context, hash []byte) (auth.User, error) {
	return scanUser(p.pool.QueryRow(ctx, `
		SELECT u.id, u.name, u.email, u.company, u.occupation, u.bio
		FROM autoeda.sessions AS s JOIN autoeda.users AS u ON u.id = s.user_id
		WHERE s.token_hash = $1 AND s.idle_expires_at > now() AND s.absolute_expires_at > now()
	`, hash))
}

func (p *Postgres) TouchSession(ctx context.Context, hash []byte) error {
	return touchSession(ctx, p.pool, hash)
}

type executor interface {
	Exec(context.Context, string, ...any) (pgconn.CommandTag, error)
}

func touchSession(ctx context.Context, db executor, hash []byte) error {
	_, err := db.Exec(ctx, `
		UPDATE autoeda.sessions
		SET last_seen_at = now(), idle_expires_at = LEAST(now() + interval '30 minutes', absolute_expires_at)
		WHERE token_hash = $1 AND idle_expires_at > clock_timestamp() AND absolute_expires_at > clock_timestamp()
			AND last_seen_at < now() - interval '1 minute'
	`, hash)
	return err
}

func (p *Postgres) DeleteSession(ctx context.Context, hash []byte) error {
	const deleteSession = "DELETE FROM autoeda.sessions WHERE token_hash = $1"
	_, err := p.pool.Exec(ctx, deleteSession, hash)
	if ctx.Err() != nil || !sessionDeleteCanRetry(err) {
		return err
	}
	// A router may have closed multiple idle sockets. Retrying deletion of this
	// same opaque token cannot revoke a different session.
	p.pool.Reset()
	_, err = p.pool.Exec(ctx, deleteSession, hash)
	return err
}

func sessionDeleteCanRetry(err error) bool {
	var postgresError *pgconn.PgError
	if errors.As(err, &postgresError) {
		switch postgresError.Code {
		case "25006", "57P01", "57P02", "57P03":
			return true
		}
		return false
	}
	var connectError *pgconn.ConnectError
	var networkError net.Error
	return pgconn.SafeToRetry(err) || errors.Is(err, io.EOF) ||
		errors.As(err, &connectError) || errors.As(err, &networkError)
}

func (p *Postgres) DeleteUserSessions(ctx context.Context, userID string) error {
	_, err := p.pool.Exec(ctx, "DELETE FROM autoeda.sessions WHERE user_id = $1", userID)
	return err
}

func (p *Postgres) UpdateProfile(ctx context.Context, tokenHash []byte, input auth.Profile) (auth.User, error) {
	var user auth.User
	err := pgx.BeginFunc(ctx, p.pool, func(tx pgx.Tx) error {
		var userID string
		// Revocation locks the same session row. Check expiry after taking the lock.
		if err := tx.QueryRow(ctx, `
			WITH active AS MATERIALIZED (
				SELECT user_id, idle_expires_at, absolute_expires_at FROM autoeda.sessions
				WHERE token_hash = $1 FOR UPDATE
			)
			SELECT user_id FROM active
			WHERE idle_expires_at > clock_timestamp() AND absolute_expires_at > clock_timestamp()
		`, tokenHash).Scan(&userID); err != nil {
			return recordError(err)
		}
		var err error
		user, err = scanUser(tx.QueryRow(ctx, `
			UPDATE autoeda.users SET name = $2, company = $3, occupation = $4, bio = $5, updated_at = now()
			WHERE id = $1 RETURNING id, name, email, company, occupation, bio
		`, userID, input.Name, input.Company, input.Role, input.Bio))
		if err != nil {
			return err
		}
		return touchSession(ctx, tx, tokenHash)
	})
	return user, err
}

func (p *Postgres) Cleanup(ctx context.Context) error {
	_, err := p.pool.Exec(ctx, `
		DELETE FROM autoeda.sessions WHERE token_hash IN (
			SELECT token_hash FROM autoeda.sessions
			WHERE idle_expires_at <= now() OR absolute_expires_at <= now()
			LIMIT 2000 FOR UPDATE SKIP LOCKED
		);
		DELETE FROM autoeda.rate_limits WHERE key IN (
			SELECT key FROM autoeda.rate_limits WHERE expires_at <= now()
			LIMIT 2000 FOR UPDATE SKIP LOCKED
		);
		DELETE FROM autoeda.login_failures WHERE key IN (
			SELECT key FROM autoeda.login_failures WHERE expires_at <= now()
			LIMIT 2000 FOR UPDATE SKIP LOCKED
		)
	`)
	return err
}

func scanUser(row pgx.Row) (auth.User, error) {
	var user auth.User
	err := row.Scan(&user.ID, &user.Name, &user.Email, &user.Company, &user.Role, &user.Bio)
	return user, recordError(err)
}

func recordError(err error) error {
	if errors.Is(err, pgx.ErrNoRows) {
		return auth.ErrMissing
	}
	return err
}
