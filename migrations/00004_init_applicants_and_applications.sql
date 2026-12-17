-- +goose Up
-- 1. Akun & profil inti pelamar
CREATE TABLE applicants (
    id                    UUID PRIMARY KEY DEFAULT uuidv7(),
    code                  VARCHAR(32) NOT NULL,
    full_name             VARCHAR(150) NOT NULL,
    email                 VARCHAR(150) NOT NULL,
    phone                 VARCHAR(30) NOT NULL,
    password_hash         TEXT NOT NULL,
    is_active             BOOLEAN NOT NULL DEFAULT TRUE,
    profile_completed_at  TIMESTAMPTZ NULL,
    email_verified_at     TIMESTAMPTZ NULL,
    created_at            TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    updated_at            TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    deleted_at            TIMESTAMPTZ NULL
);

CREATE UNIQUE INDEX uq_applicants_code
    ON applicants (code) WHERE deleted_at IS NULL;

CREATE UNIQUE INDEX uq_applicants_email_lower
    ON applicants (LOWER(email)) WHERE deleted_at IS NULL;

CREATE TRIGGER trg_applicants_updated_at
    BEFORE UPDATE ON applicants
    FOR EACH ROW EXECUTE FUNCTION trigger_set_updated_at();

-- 2. Metadata file pelamar (CV & FOTO_PROFILE, maks. 500 KB)
CREATE TABLE applicant_files (
    id             UUID PRIMARY KEY DEFAULT uuidv7(),
    applicant_id   UUID NOT NULL REFERENCES applicants(id) ON DELETE RESTRICT,
    file_kind      VARCHAR(32) NOT NULL,
    original_name  VARCHAR(255) NOT NULL,
    storage_key    TEXT NOT NULL,
    mime_type      VARCHAR(100) NOT NULL,
    size_bytes     BIGINT NOT NULL CHECK (size_bytes > 0 AND size_bytes <= 512000),
    is_active      BOOLEAN NOT NULL DEFAULT TRUE,
    created_at     TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    deleted_at     TIMESTAMPTZ NULL,
    CONSTRAINT chk_applicant_files_kind CHECK (file_kind IN ('CV', 'FOTO_PROFILE', 'IJAZAH/NILAI'))
);

CREATE UNIQUE INDEX uq_applicant_active_file
    ON applicant_files (applicant_id, file_kind)
    WHERE is_active = TRUE AND deleted_at IS NULL;

-- 3. Data keluarga (Ayah, Ibu, & Kontak Darurat opsional)
CREATE TABLE applicant_family_members (
    id              UUID PRIMARY KEY DEFAULT uuidv7(),
    applicant_id    UUID NOT NULL REFERENCES applicants(id) ON DELETE RESTRICT,
    relation_type   VARCHAR(20) NOT NULL,
    full_name       VARCHAR(150) NULL,
    phone           VARCHAR(30) NULL,
    relation_label  VARCHAR(50) NULL,
    education_level VARCHAR(100) NULL,
    occupation      VARCHAR(100) NULL,
    age             SMALLINT NULL CHECK (age BETWEEN 0 AND 120),
    created_at      TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    updated_at      TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    deleted_at      TIMESTAMPTZ NULL,
    CONSTRAINT chk_family_relation_type CHECK (relation_type IN ('FATHER', 'MOTHER', 'EMERGENCY'))
);

CREATE UNIQUE INDEX uq_applicant_family_relation
    ON applicant_family_members (applicant_id, relation_type)
    WHERE deleted_at IS NULL;

CREATE TRIGGER trg_applicant_family_members_updated_at
    BEFORE UPDATE ON applicant_family_members
    FOR EACH ROW EXECUTE FUNCTION trigger_set_updated_at();

-- 4. Pengalaman kerja (maks. 5 ditegakkan di service Go + FOR UPDATE lock)
CREATE TABLE applicant_experiences (
    id                  UUID PRIMARY KEY DEFAULT uuidv7(),
    applicant_id        UUID NOT NULL REFERENCES applicants(id) ON DELETE RESTRICT,
    company_name        VARCHAR(150) NOT NULL,
    job_title           VARCHAR(120) NOT NULL,
    employment_type_id  UUID NOT NULL REFERENCES employment_types(id) ON DELETE RESTRICT,
    province_code       VARCHAR(2) NULL,
    province_name       VARCHAR(100) NULL,
    city_name           VARCHAR(100) NOT NULL,
    country             VARCHAR(100) NOT NULL DEFAULT 'Indonesia',
    start_date          DATE NOT NULL,
    end_date            DATE NULL,
    is_current          BOOLEAN NOT NULL DEFAULT FALSE,
    description         TEXT NULL,
    created_at          TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    updated_at          TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    deleted_at          TIMESTAMPTZ NULL,
    CONSTRAINT chk_experience_dates CHECK (end_date IS NULL OR end_date >= start_date)
);

CREATE INDEX idx_applicant_experiences_applicant
    ON applicant_experiences (applicant_id, start_date DESC)
    WHERE deleted_at IS NULL;

CREATE TRIGGER trg_applicant_experiences_updated_at
    BEFORE UPDATE ON applicant_experiences
    FOR EACH ROW EXECUTE FUNCTION trigger_set_updated_at();

-- 5. Riwayat pendidikan (input teks bebas + date form)
CREATE TABLE applicant_educations (
    id                UUID PRIMARY KEY DEFAULT uuidv7(),
    applicant_id      UUID NOT NULL REFERENCES applicants(id) ON DELETE RESTRICT,
    institution_name  VARCHAR(150) NOT NULL,
    education_level   VARCHAR(100) NOT NULL,
    major             VARCHAR(120) NULL,
    start_date        DATE NOT NULL,
    end_date          DATE NULL,
    is_current        BOOLEAN NOT NULL DEFAULT FALSE,
    description       TEXT NULL,
    created_at        TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    updated_at        TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    deleted_at        TIMESTAMPTZ NULL,
    CONSTRAINT chk_education_dates CHECK (end_date IS NULL OR end_date >= start_date)
);

CREATE INDEX idx_applicant_educations_applicant
    ON applicant_educations (applicant_id, start_date DESC)
    WHERE deleted_at IS NULL;

CREATE TRIGGER trg_applicant_educations_updated_at
    BEFORE UPDATE ON applicant_educations
    FOR EACH ROW EXECUTE FUNCTION trigger_set_updated_at();

-- 6. Lamaran pekerjaan (induk untuk screening & tes online nanti)
CREATE TABLE applications (
    id                UUID PRIMARY KEY DEFAULT uuidv7(),
    code              VARCHAR(32) NOT NULL,
    job_posting_id    UUID NOT NULL REFERENCES job_postings(id) ON DELETE RESTRICT,
    applicant_id      UUID NOT NULL REFERENCES applicants(id) ON DELETE RESTRICT,
    cv_file_id        UUID NOT NULL REFERENCES applicant_files(id) ON DELETE RESTRICT,
    photo_file_id     UUID NULL REFERENCES applicant_files(id) ON DELETE RESTRICT,
    status            VARCHAR(20) NOT NULL DEFAULT 'APPLIED',
    status_last       VARCHAR(20) NULL,
    profile_snapshot  JSONB NOT NULL,
    submitted_at      TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    created_at        TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    updated_at        TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    deleted_at        TIMESTAMPTZ NULL,
    CONSTRAINT chk_application_status CHECK (
        status IN ('APPLIED', 'PSIKOTEST', 'DISC', 'KRAEPELIN', 'ACCEPTED', 'REJECTED', 'WITHDRAW')
    ),
    CONSTRAINT chk_application_status_last_values CHECK (
        status_last IS NULL OR status_last IN ('APPLIED', 'PSIKOTEST', 'DISC', 'KRAEPELIN', 'ACCEPTED')
    ),
    CONSTRAINT chk_application_status_last_consistency CHECK (
        (status IN ('REJECTED', 'WITHDRAW') AND status_last IS NOT NULL)
        OR (status NOT IN ('REJECTED', 'WITHDRAW') AND status_last IS NULL)
    )
);

CREATE UNIQUE INDEX uq_applications_code
    ON applications (code) WHERE deleted_at IS NULL;

CREATE UNIQUE INDEX uq_applications_job_applicant
    ON applications (job_posting_id, applicant_id)
    WHERE deleted_at IS NULL;

CREATE INDEX idx_applications_job_status
    ON applications (job_posting_id, status)
    WHERE deleted_at IS NULL;

CREATE TRIGGER trg_applications_updated_at
    BEFORE UPDATE ON applications
    FOR EACH ROW EXECUTE FUNCTION trigger_set_updated_at();

-- 7. Audit trail perpindahan status lamaran
CREATE TABLE application_status_logs (
    id              UUID PRIMARY KEY DEFAULT uuidv7(),
    application_id  UUID NOT NULL REFERENCES applications(id) ON DELETE RESTRICT,
    from_status     VARCHAR(20) NULL,
    to_status       VARCHAR(20) NOT NULL,
    actor_type      VARCHAR(20) NOT NULL,
    actor_id        UUID NULL,
    note            TEXT NULL,
    created_at      TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    CONSTRAINT chk_status_log_to CHECK (
        to_status IN ('APPLIED', 'PSIKOTEST', 'DISC', 'KRAEPELIN', 'ACCEPTED', 'REJECTED', 'WITHDRAW')
    ),
    CONSTRAINT chk_status_log_actor CHECK (
        actor_type IN ('APPLICANT', 'ADMIN', 'SYSTEM')
    )
);

CREATE INDEX idx_status_logs_application
    ON application_status_logs (application_id, created_at ASC);

-- +goose Down
DROP TABLE IF EXISTS application_status_logs;
DROP TABLE IF EXISTS applications;
DROP TABLE IF EXISTS applicant_educations;
DROP TABLE IF EXISTS applicant_experiences;
DROP TABLE IF EXISTS applicant_family_members;
DROP TABLE IF EXISTS applicant_files;
DROP TABLE IF EXISTS applicants;