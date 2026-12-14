-- +goose Up
CREATE TABLE job_postings (
    id                 UUID PRIMARY KEY DEFAULT uuidv7(),
    code               VARCHAR(40) NOT NULL,
    slug               VARCHAR(160) NOT NULL,
    title              VARCHAR(150) NOT NULL,

    department_id      UUID NOT NULL REFERENCES departments(id) ON DELETE RESTRICT,
    job_location_id    UUID NOT NULL REFERENCES job_locations(id) ON DELETE RESTRICT,
    job_level_id       UUID NOT NULL REFERENCES job_levels(id) ON DELETE RESTRICT,
    employment_type_id UUID NOT NULL REFERENCES employment_types(id) ON DELETE RESTRICT,

    work_mode          VARCHAR(20) NOT NULL DEFAULT 'ONSITE'
                       CHECK (work_mode IN ('ONSITE', 'HYBRID', 'REMOTE')),
    headcount          SMALLINT NOT NULL DEFAULT 1
                       CHECK (headcount >= 1),

    salary_min         BIGINT CHECK (salary_min IS NULL OR salary_min >= 0),
    salary_max         BIGINT CHECK (salary_max IS NULL OR salary_max >= 0),
    salary_currency    VARCHAR(3) NOT NULL DEFAULT 'IDR',
    is_salary_visible  BOOLEAN NOT NULL DEFAULT FALSE,

    summary            TEXT,
    description        TEXT NOT NULL,
    requirements       TEXT NOT NULL,
    benefits           TEXT,

    status             VARCHAR(20) NOT NULL DEFAULT 'DRAFT'
                       CHECK (status IN ('DRAFT', 'PUBLISHED', 'CLOSED', 'ARCHIVED')),
    published_at       TIMESTAMPTZ,
    closed_at          TIMESTAMPTZ,
    expires_at         TIMESTAMPTZ,

    created_by         UUID NOT NULL REFERENCES users(id) ON DELETE RESTRICT,
    updated_by         UUID REFERENCES users(id) ON DELETE SET NULL,
    created_at         TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    updated_at         TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    deleted_at         TIMESTAMPTZ,

    CONSTRAINT chk_job_postings_salary_range
        CHECK (salary_min IS NULL OR salary_max IS NULL OR salary_max >= salary_min)
);

CREATE UNIQUE INDEX uq_job_postings_code_active
    ON job_postings (UPPER(code)) WHERE deleted_at IS NULL;

CREATE UNIQUE INDEX uq_job_postings_slug_active
    ON job_postings (LOWER(slug)) WHERE deleted_at IS NULL;

CREATE INDEX idx_job_postings_status_published
    ON job_postings (status, published_at DESC) WHERE deleted_at IS NULL;

CREATE INDEX idx_job_postings_department_id
    ON job_postings (department_id) WHERE deleted_at IS NULL;

CREATE INDEX idx_job_postings_location_id
    ON job_postings (job_location_id) WHERE deleted_at IS NULL;

CREATE INDEX idx_job_postings_title_trgm
    ON job_postings USING GIN (title gin_trgm_ops) WHERE deleted_at IS NULL;

CREATE TRIGGER trg_job_postings_updated_at
    BEFORE UPDATE ON job_postings FOR EACH ROW EXECUTE FUNCTION trigger_set_updated_at();

CREATE TABLE job_posting_skills (
    job_posting_id UUID NOT NULL REFERENCES job_postings(id) ON DELETE CASCADE,
    skill_id       UUID NOT NULL REFERENCES skills(id) ON DELETE RESTRICT,
    is_required    BOOLEAN NOT NULL DEFAULT TRUE,
    created_at     TIMESTAMPTZ NOT NULL DEFAULT NOW(),

    PRIMARY KEY (job_posting_id, skill_id)
);

CREATE INDEX idx_job_posting_skills_skill_id ON job_posting_skills (skill_id);

-- +goose Down
DROP TABLE IF EXISTS job_posting_skills;
DROP TRIGGER IF EXISTS trg_job_postings_updated_at ON job_postings;
DROP TABLE IF EXISTS job_postings;