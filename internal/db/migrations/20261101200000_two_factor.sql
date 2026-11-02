-- +goose Up
CREATE TABLE user_totp (
    user_id UUID PRIMARY KEY REFERENCES users (id) ON DELETE CASCADE,
    secret BYTEA NOT NULL,
    confirmed_at TIMESTAMPTZ,
    last_used_step BIGINT NOT NULL DEFAULT 0,
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    CONSTRAINT user_totp_last_used_step_check CHECK (last_used_step >= 0)
);

CREATE TABLE two_factor_challenges (
    token_hash TEXT PRIMARY KEY,
    user_id UUID NOT NULL REFERENCES users (id) ON DELETE CASCADE,
    remember BOOLEAN NOT NULL DEFAULT FALSE,
    attempts INT NOT NULL DEFAULT 0,
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    expires_at TIMESTAMPTZ NOT NULL,
    CONSTRAINT two_factor_challenges_token_hash_length CHECK (char_length(token_hash) = 64),
    CONSTRAINT two_factor_challenges_attempts_check CHECK (attempts >= 0)
);
CREATE INDEX idx_two_factor_challenges_expires_at ON two_factor_challenges (expires_at);
CREATE INDEX idx_two_factor_challenges_user ON two_factor_challenges (user_id);

CREATE TABLE two_factor_recovery_codes (
    user_id UUID NOT NULL REFERENCES user_totp (user_id) ON DELETE CASCADE,
    code_hash TEXT NOT NULL,
    used_at TIMESTAMPTZ,
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    PRIMARY KEY (user_id, code_hash),
    CONSTRAINT two_factor_recovery_codes_code_hash_length CHECK (char_length(code_hash) = 64)
);

CREATE TABLE two_factor_trusted_devices (
    token_hash TEXT PRIMARY KEY,
    user_id UUID NOT NULL REFERENCES user_totp (user_id) ON DELETE CASCADE,
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    expires_at TIMESTAMPTZ NOT NULL,
    CONSTRAINT two_factor_trusted_devices_token_hash_length CHECK (char_length(token_hash) = 64)
);
CREATE INDEX idx_two_factor_trusted_devices_user ON two_factor_trusted_devices (user_id);
CREATE INDEX idx_two_factor_trusted_devices_expires_at ON two_factor_trusted_devices (expires_at);

-- +goose Down
DROP TABLE two_factor_trusted_devices;
DROP TABLE two_factor_recovery_codes;
DROP TABLE two_factor_challenges;
DROP TABLE user_totp;
