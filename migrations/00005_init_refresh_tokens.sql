-- +goose Up
CREATE TABLE refresh_tokens (
    id          UUID PRIMARY KEY DEFAULT uuidv7(),
    actor_type  VARCHAR(20) NOT NULL CHECK (actor_type IN ('admin', 'applicant')),
    subject_id  UUID NOT NULL,          -- users.id atau applicants.id
    family_id   UUID NOT NULL,          -- grup sesi untuk deteksi reuse token curian
    token_hash  CHAR(64) NOT NULL UNIQUE,
    expires_at  TIMESTAMPTZ NOT NULL,
    revoked_at  TIMESTAMPTZ NULL,
    replaced_by UUID NULL,
    created_at  TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

CREATE INDEX idx_refresh_tokens_subject ON refresh_tokens (actor_type, subject_id) WHERE revoked_at IS NULL;
CREATE INDEX idx_refresh_tokens_family  ON refresh_tokens (family_id) WHERE revoked_at IS NULL;

-- +goose Down
DROP TABLE IF EXISTS refresh_tokens;
