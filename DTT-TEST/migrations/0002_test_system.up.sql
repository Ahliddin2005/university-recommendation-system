ALTER TABLE applicants ADD COLUMN IF NOT EXISTS phone TEXT;

CREATE TABLE IF NOT EXISTS subjects (
    id BIGSERIAL PRIMARY KEY,
    code TEXT NOT NULL UNIQUE,
    title TEXT NOT NULL
);

CREATE TABLE IF NOT EXISTS questions (
    id BIGSERIAL PRIMARY KEY,
    subject_id BIGINT NOT NULL REFERENCES subjects(id) ON DELETE CASCADE,
    text TEXT NOT NULL,
    option_a TEXT NOT NULL,
    option_b TEXT NOT NULL,
    option_c TEXT NOT NULL,
    option_d TEXT NOT NULL,
    image_path TEXT,
    correct_option CHAR(1) NOT NULL,
    difficulty SMALLINT NOT NULL DEFAULT 1,
    created_at TIMESTAMP NOT NULL DEFAULT NOW()
);

CREATE TABLE IF NOT EXISTS test_sessions (
    id BIGSERIAL PRIMARY KEY,
    applicant_id BIGINT NOT NULL REFERENCES applicants(id) ON DELETE CASCADE,
    status TEXT NOT NULL,
    started_at TIMESTAMP NOT NULL DEFAULT NOW(),
    expires_at TIMESTAMP NOT NULL,
    finished_at TIMESTAMP
);

CREATE TABLE IF NOT EXISTS session_questions (
    session_id BIGINT NOT NULL REFERENCES test_sessions(id) ON DELETE CASCADE,
    subject_id BIGINT NOT NULL REFERENCES subjects(id) ON DELETE CASCADE,
    question_id BIGINT NOT NULL REFERENCES questions(id) ON DELETE CASCADE,
    PRIMARY KEY (session_id, question_id)
);

CREATE TABLE IF NOT EXISTS answers (
    session_id BIGINT NOT NULL REFERENCES test_sessions(id) ON DELETE CASCADE,
    question_id BIGINT NOT NULL REFERENCES questions(id) ON DELETE CASCADE,
    chosen_option CHAR(1) NOT NULL,
    is_correct BOOLEAN NOT NULL,
    PRIMARY KEY (session_id, question_id)
);

ALTER TABLE test_scores ADD COLUMN IF NOT EXISTS session_id BIGINT REFERENCES test_sessions(id);
ALTER TABLE recommendations ADD COLUMN IF NOT EXISTS session_id BIGINT REFERENCES test_sessions(id);
ALTER TABLE questions ADD COLUMN IF NOT EXISTS image_path TEXT;

INSERT INTO subjects (code, title) VALUES
('TJ', 'Таджикский язык'),
('MATH', 'Математика'),
('CHEM', 'Химия'),
('PHYS', 'Физика')
ON CONFLICT (code) DO NOTHING;
