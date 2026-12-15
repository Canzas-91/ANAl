CREATE TABLE autoeda.users (
    id uuid PRIMARY KEY DEFAULT gen_random_uuid(),
    email text NOT NULL UNIQUE CHECK (char_length(email) BETWEEN 3 AND 254 AND email = lower(email)),
    password_hash text NOT NULL,
    name text NOT NULL CHECK (char_length(name) BETWEEN 2 AND 80),
    company text NOT NULL DEFAULT '' CHECK (char_length(company) <= 100),
    occupation text NOT NULL CHECK (occupation IN
        ('Аналитик данных', 'Data Scientist', 'Разработчик', 'Студент', 'Исследователь', 'Другое')),
    bio text NOT NULL DEFAULT '' CHECK (char_length(bio) <= 500),
    created_at timestamptz NOT NULL DEFAULT now(),
    updated_at timestamptz NOT NULL DEFAULT now()
);

CREATE TABLE autoeda.sessions (
    token_hash bytea PRIMARY KEY CHECK (octet_length(token_hash) = 32),
    user_id uuid NOT NULL REFERENCES autoeda.users(id) ON DELETE CASCADE,
    last_seen_at timestamptz NOT NULL DEFAULT now(),
    idle_expires_at timestamptz NOT NULL DEFAULT now() + interval '30 minutes',
    absolute_expires_at timestamptz NOT NULL DEFAULT now() + interval '12 hours'
);
CREATE INDEX sessions_by_user ON autoeda.sessions(user_id);
CREATE INDEX sessions_idle_expiry ON autoeda.sessions(idle_expires_at);
CREATE INDEX sessions_absolute_expiry ON autoeda.sessions(absolute_expires_at);

CREATE TABLE autoeda.rate_limits (
    key bytea PRIMARY KEY CHECK (octet_length(key) = 32),
    hits integer NOT NULL CHECK (hits > 0),
    expires_at timestamptz NOT NULL
);
CREATE INDEX rate_limits_expiry ON autoeda.rate_limits(expires_at);

GRANT USAGE ON SCHEMA autoeda TO autoeda_app;
GRANT SELECT, INSERT, UPDATE (name, company, occupation, bio, updated_at) ON autoeda.users TO autoeda_app;
GRANT SELECT, INSERT, DELETE, UPDATE (last_seen_at, idle_expires_at) ON autoeda.sessions TO autoeda_app;
GRANT SELECT, INSERT, UPDATE, DELETE ON autoeda.rate_limits TO autoeda_app;
