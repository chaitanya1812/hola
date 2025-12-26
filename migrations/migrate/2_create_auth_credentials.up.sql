CREATE EXTENSION IF NOT EXISTS pgcrypto; -- or: CREATE EXTENSION IF NOT EXISTS "pgcrypto";

CREATE TABLE auth_credentials (
    id          uuid PRIMARY KEY DEFAULT gen_random_uuid(),
    user_id     uuid NOT NULL,
    password_hash text NOT NULL,
    created_at  timestamptz NOT NULL DEFAULT now(),

    CONSTRAINT fk_auth_credentials_user
        FOREIGN KEY (user_id) REFERENCES users(id)
);
