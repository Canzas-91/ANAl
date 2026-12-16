package store

import (
	"context"
	"crypto/sha256"
	"errors"
	"time"

	"github.com/jackc/pgx/v5"
)

func (p *Postgres) Allow(ctx context.Context, scope, value string, max int, window time.Duration) (time.Duration, error) {
	key := sha256.Sum256([]byte(scope + "\x00" + value))
	var hits int
	err := p.pool.QueryRow(ctx, `
		INSERT INTO autoeda.rate_limits AS bucket (key, hits, expires_at)
		VALUES ($1, 1, now() + make_interval(secs => $2))
		ON CONFLICT (key) DO UPDATE SET
			hits = CASE WHEN bucket.expires_at <= now() THEN 1 ELSE bucket.hits + 1 END,
			expires_at = CASE WHEN bucket.expires_at <= now() THEN EXCLUDED.expires_at ELSE bucket.expires_at END
		WHERE bucket.expires_at <= now() OR bucket.hits < $3
		RETURNING hits
	`, key[:], window.Seconds(), max).Scan(&hits)
	if !errors.Is(err, pgx.ErrNoRows) {
		return 0, err
	}
	var seconds int
	err = p.pool.QueryRow(ctx, `
		SELECT GREATEST(1, ceil(extract(epoch FROM expires_at - clock_timestamp())))::int
		FROM autoeda.rate_limits WHERE key = $1
	`, key[:]).Scan(&seconds)
	if errors.Is(err, pgx.ErrNoRows) {
		return time.Second, nil
	}
	return time.Duration(seconds) * time.Second, err
}

func (p *Postgres) LoginRetryAfter(ctx context.Context, key []byte) (time.Duration, error) {
	var seconds int
	err := p.pool.QueryRow(ctx, `
		SELECT COALESCE(GREATEST(0, ceil(extract(epoch FROM blocked_until - clock_timestamp()))), 0)::int
		FROM autoeda.login_failures WHERE key = $1 AND expires_at > clock_timestamp()
	`, key).Scan(&seconds)
	if errors.Is(err, pgx.ErrNoRows) {
		return 0, nil
	}
	return time.Duration(seconds) * time.Second, err
}

func (p *Postgres) RecordLoginFailure(ctx context.Context, key []byte) error {
	// After five failures, require 15 seconds of cooldown, up to 240 seconds.
	_, err := p.pool.Exec(ctx, `
		INSERT INTO autoeda.login_failures AS bucket (key, failures, expires_at)
		VALUES ($1, 1, now() + interval '15 minutes')
		ON CONFLICT (key) DO UPDATE SET
			failures = CASE WHEN bucket.expires_at <= now() THEN 1 ELSE LEAST(9, bucket.failures + 1) END,
			expires_at = EXCLUDED.expires_at,
			blocked_until = CASE
				WHEN bucket.expires_at <= now() OR bucket.failures < 4 THEN NULL
				ELSE now() + make_interval(secs => 15 * (1 << LEAST(4, GREATEST(0, bucket.failures - 4))))
			END
	`, key)
	return err
}
