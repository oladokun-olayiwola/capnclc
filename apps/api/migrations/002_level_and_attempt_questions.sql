-- Track the chosen CEFR level on each attempt
ALTER TABLE attempts
ADD COLUMN cefr_level TEXT NOT NULL DEFAULT 'A1';

-- Store the exact sampled questions for an attempt so refresh keeps the same set
CREATE TABLE attempt_questions (
    attempt_id UUID NOT NULL REFERENCES attempts(id) ON DELETE CASCADE,
    question_id UUID NOT NULL REFERENCES questions(id) ON DELETE CASCADE,
    position INT NOT NULL,
    PRIMARY KEY (attempt_id, question_id)
);

-- Speed up random sampling by exam + module + level
CREATE INDEX idx_questions_exam_module_level
ON questions(exam_id, module, cefr_level);