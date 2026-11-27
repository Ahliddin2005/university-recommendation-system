DELETE FROM subjects WHERE code IN ('TJ','MATH','CHEM','PHYS');

ALTER TABLE recommendations DROP COLUMN IF EXISTS session_id;
ALTER TABLE test_scores DROP COLUMN IF EXISTS session_id;

DROP TABLE IF EXISTS answers;
DROP TABLE IF EXISTS session_questions;
DROP TABLE IF EXISTS test_sessions;
DROP TABLE IF EXISTS questions;
DROP TABLE IF EXISTS subjects;

ALTER TABLE applicants DROP COLUMN IF EXISTS phone;
