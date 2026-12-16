CREATE TABLE autoeda.login_failures (
    key bytea PRIMARY KEY CHECK (octet_length(key) = 32),
    failures integer NOT NULL CHECK (failures BETWEEN 1 AND 9),
    blocked_until timestamptz,
    expires_at timestamptz NOT NULL
);
CREATE INDEX login_failures_expiry ON autoeda.login_failures(expires_at);

GRANT SELECT, INSERT, UPDATE, DELETE ON autoeda.login_failures TO autoeda_app;
