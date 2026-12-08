-- +goose Up
CREATE EXTENSION IF NOT EXISTS pg_trgm;

CREATE TABLE departments (
    id         UUID PRIMARY KEY DEFAULT uuidv7(),
    code       VARCHAR(30) NOT NULL,
    name       VARCHAR(120) NOT NULL,
    is_active  BOOLEAN NOT NULL DEFAULT TRUE,
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    updated_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    deleted_at TIMESTAMPTZ
);
CREATE UNIQUE INDEX uq_departments_code_active ON departments (UPPER(code)) WHERE deleted_at IS NULL;

CREATE TABLE job_locations (
    id         UUID PRIMARY KEY DEFAULT uuidv7(),
    code       VARCHAR(30) NOT NULL,
    name       VARCHAR(120) NOT NULL,
    city       VARCHAR(100) NOT NULL,
    province   VARCHAR(100),
    country    VARCHAR(100) NOT NULL DEFAULT 'Indonesia',
    is_active  BOOLEAN NOT NULL DEFAULT TRUE,
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    updated_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    deleted_at TIMESTAMPTZ
);
CREATE UNIQUE INDEX uq_job_locations_code_active ON job_locations (UPPER(code)) WHERE deleted_at IS NULL;

CREATE TABLE job_levels (
    id         UUID PRIMARY KEY DEFAULT uuidv7(),
    code       VARCHAR(30) NOT NULL,
    name       VARCHAR(100) NOT NULL,
    rank_order SMALLINT NOT NULL DEFAULT 0,
    is_active  BOOLEAN NOT NULL DEFAULT TRUE,
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    updated_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    deleted_at TIMESTAMPTZ
);
CREATE UNIQUE INDEX uq_job_levels_code_active ON job_levels (UPPER(code)) WHERE deleted_at IS NULL;

CREATE TABLE employment_types (
    id         UUID PRIMARY KEY DEFAULT uuidv7(),
    code       VARCHAR(30) NOT NULL,
    name       VARCHAR(100) NOT NULL,
    is_active  BOOLEAN NOT NULL DEFAULT TRUE,
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    updated_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    deleted_at TIMESTAMPTZ
);
CREATE UNIQUE INDEX uq_employment_types_code_active ON employment_types (UPPER(code)) WHERE deleted_at IS NULL;

CREATE TABLE skills (
    id         UUID PRIMARY KEY DEFAULT uuidv7(),
    slug       VARCHAR(100) NOT NULL,
    name       VARCHAR(100) NOT NULL,
    category   VARCHAR(80),
    is_active  BOOLEAN NOT NULL DEFAULT TRUE,
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    updated_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    deleted_at TIMESTAMPTZ
);
CREATE UNIQUE INDEX uq_skills_slug_active ON skills (LOWER(slug)) WHERE deleted_at IS NULL;
CREATE INDEX idx_skills_name_trgm ON skills USING GIN (name gin_trgm_ops) WHERE deleted_at IS NULL;

CREATE TRIGGER trg_departments_updated_at
    BEFORE UPDATE ON departments FOR EACH ROW EXECUTE FUNCTION trigger_set_updated_at();
CREATE TRIGGER trg_job_locations_updated_at
    BEFORE UPDATE ON job_locations FOR EACH ROW EXECUTE FUNCTION trigger_set_updated_at();
CREATE TRIGGER trg_job_levels_updated_at
    BEFORE UPDATE ON job_levels FOR EACH ROW EXECUTE FUNCTION trigger_set_updated_at();
CREATE TRIGGER trg_employment_types_updated_at
    BEFORE UPDATE ON employment_types FOR EACH ROW EXECUTE FUNCTION trigger_set_updated_at();
CREATE TRIGGER trg_skills_updated_at
    BEFORE UPDATE ON skills FOR EACH ROW EXECUTE FUNCTION trigger_set_updated_at();

-- +goose Down
DROP TRIGGER IF EXISTS trg_skills_updated_at ON skills;
DROP TRIGGER IF EXISTS trg_employment_types_updated_at ON employment_types;
DROP TRIGGER IF EXISTS trg_job_levels_updated_at ON job_levels;
DROP TRIGGER IF EXISTS trg_job_locations_updated_at ON job_locations;
DROP TRIGGER IF EXISTS trg_departments_updated_at ON departments;
DROP TABLE IF EXISTS skills;
DROP TABLE IF EXISTS employment_types;
DROP TABLE IF EXISTS job_levels;
DROP TABLE IF EXISTS job_locations;
DROP TABLE IF EXISTS departments;