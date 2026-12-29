CREATE EXTENSION IF NOT EXISTS "pgcrypto";

CREATE TABLE users (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    email TEXT UNIQUE NOT NULL,
    password_hash TEXT NOT NULL,
    full_name TEXT NOT NULL,
    target_exam TEXT NOT NULL DEFAULT 'TEF',
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

CREATE TABLE exams (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    type TEXT NOT NULL CHECK (type IN ('TEF', 'TCF')),
    title TEXT NOT NULL,
    description TEXT NOT NULL DEFAULT '',
    is_published BOOLEAN NOT NULL DEFAULT FALSE,
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

CREATE TABLE questions (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    exam_id UUID NOT NULL REFERENCES exams(id) ON DELETE CASCADE,
    module TEXT NOT NULL CHECK (module IN ('LISTENING', 'READING', 'WRITING', 'SPEAKING')),
    position INT NOT NULL,
    prompt_text TEXT NOT NULL,
    passage_text TEXT,
    audio_url TEXT,
    options JSONB,
    correct_option INT,
    points INT NOT NULL DEFAULT 1,
    cefr_level TEXT NOT NULL DEFAULT 'B2',
    UNIQUE (exam_id, module, position)
);

CREATE TABLE attempts (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    user_id UUID NOT NULL REFERENCES users(id) ON DELETE CASCADE,
    exam_id UUID NOT NULL REFERENCES exams(id) ON DELETE CASCADE,
    module TEXT NOT NULL CHECK (module IN ('LISTENING', 'READING', 'WRITING', 'SPEAKING')),
    status TEXT NOT NULL DEFAULT 'IN_PROGRESS' CHECK (status IN ('IN_PROGRESS', 'SUBMITTED')),
    started_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    expires_at TIMESTAMPTZ NOT NULL,
    submitted_at TIMESTAMPTZ,
    raw_score INT,
    nclc_level INT
);

CREATE TABLE attempt_responses (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    attempt_id UUID NOT NULL REFERENCES attempts(id) ON DELETE CASCADE,
    question_id UUID NOT NULL REFERENCES questions(id) ON DELETE CASCADE,
    selected_option INT,
    text_response TEXT,
    audio_response_url TEXT,
    ai_feedback JSONB,
    is_correct BOOLEAN,
    UNIQUE (attempt_id, question_id)
);

CREATE INDEX idx_questions_exam_module ON questions(exam_id, module, position);
CREATE INDEX idx_attempts_user_id ON attempts(user_id, started_at DESC);