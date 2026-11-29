-- +goose Up
CREATE TABLE users (
    id               uuid        PRIMARY KEY DEFAULT gen_random_uuid(),
    email            text        NOT NULL,
    name             text        NOT NULL,
    -- NULL for users who sign in only through an external identity provider.
    password_hash    text,
    status           text        NOT NULL DEFAULT 'active' CHECK (status IN ('active', 'disabled')),
    -- Subject claim from an external identity provider, when linked.
    identity_subject text,
    last_login_at    timestamptz,
    created_at       timestamptz NOT NULL DEFAULT now(),
    updated_at       timestamptz NOT NULL DEFAULT now()
);

-- Email addresses are unique regardless of letter case.
CREATE UNIQUE INDEX users_email_lower_key ON users (lower(email));
CREATE UNIQUE INDEX users_identity_subject_key ON users (identity_subject) WHERE identity_subject IS NOT NULL;

-- +goose Down
DROP TABLE users;
