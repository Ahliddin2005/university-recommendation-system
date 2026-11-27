CREATE TABLE IF NOT EXISTS applicants (
    id BIGSERIAL PRIMARY KEY,
    full_name TEXT NOT NULL,
    created_at TIMESTAMP NOT NULL DEFAULT NOW()
);

CREATE TABLE IF NOT EXISTS test_scores (
    id BIGSERIAL PRIMARY KEY,
    applicant_id BIGINT NOT NULL REFERENCES applicants(id) ON DELETE CASCADE,
    tajik NUMERIC(5,2) NOT NULL,
    math NUMERIC(5,2) NOT NULL,
    chemistry NUMERIC(5,2) NOT NULL,
    physics NUMERIC(5,2) NOT NULL,
    total NUMERIC(6,2) NOT NULL,
    created_at TIMESTAMP NOT NULL DEFAULT NOW()
);

CREATE TABLE IF NOT EXISTS majors (
    id BIGSERIAL PRIMARY KEY,
    code TEXT NOT NULL UNIQUE,
    title TEXT NOT NULL,
    subgroup TEXT NOT NULL,
    cluster INT NOT NULL DEFAULT 1,
    is_active BOOLEAN NOT NULL DEFAULT TRUE,
    created_at TIMESTAMP NOT NULL DEFAULT NOW()
);

CREATE TABLE IF NOT EXISTS major_profiles (
    id BIGSERIAL PRIMARY KEY,
    major_id BIGINT NOT NULL UNIQUE REFERENCES majors(id) ON DELETE CASCADE,
    w_tajik NUMERIC(4,3) NOT NULL,
    w_math NUMERIC(4,3) NOT NULL,
    w_chem NUMERIC(4,3) NOT NULL,
    w_phys NUMERIC(4,3) NOT NULL,
    updated_at TIMESTAMP NOT NULL DEFAULT NOW()
);

CREATE TABLE IF NOT EXISTS history_scores (
    id BIGSERIAL PRIMARY KEY,
    major_id BIGINT NOT NULL REFERENCES majors(id) ON DELETE CASCADE,
    year INT NOT NULL,
    min_score NUMERIC(6,2) NOT NULL,
    avg_score NUMERIC(6,2) NOT NULL,
    max_score NUMERIC(6,2) NOT NULL,
    UNIQUE (major_id, year)
);

CREATE TABLE IF NOT EXISTS recommendations (
    id BIGSERIAL PRIMARY KEY,
    applicant_id BIGINT NOT NULL REFERENCES applicants(id) ON DELETE CASCADE,
    major_id BIGINT NOT NULL REFERENCES majors(id) ON DELETE CASCADE,
    final_score NUMERIC(5,2) NOT NULL,
    fit_score NUMERIC(5,2) NOT NULL,
    profile_match NUMERIC(5,2) NOT NULL,
    created_at TIMESTAMP NOT NULL DEFAULT NOW()
);

CREATE TABLE IF NOT EXISTS subgroup_rules (
    id BIGSERIAL PRIMARY KEY,
    name TEXT NOT NULL,
    rule_json TEXT NOT NULL
);
