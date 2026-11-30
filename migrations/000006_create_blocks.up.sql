CREATE TABLE IF NOT EXISTS blocks (
    id SERIAL PRIMARY KEY,
    user_id_a UUID NOT NULL REFERENCES users (id) ON DELETE CASCADE,
    user_id_b UUID NOT NULL REFERENCES users (id) ON DELETE CASCADE,
    created_at TIMESTAMPTZ NOT NULL DEFAULT CURRENT_TIMESTAMP,
    CHECK (user_id_a < user_id_b),
    UNIQUE (user_id_a, user_id_b)
);

CREATE INDEX IF NOT EXISTS idx_blocks_users_b ON blocks (user_id_b);