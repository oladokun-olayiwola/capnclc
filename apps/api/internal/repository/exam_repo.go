package repository

import (
	"context"
	"encoding/json"
	"fmt"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/oladokun-olayiwola/capnclc/apps/api/internal/domain"
)

type ExamRepository struct {
	pool *pgxpool.Pool
}

func NewExamRepository(pool *pgxpool.Pool) *ExamRepository {
	return &ExamRepository{pool: pool}
}

func (r *ExamRepository) ListPublishedExams(ctx context.Context, examType *domain.ExamType) ([]domain.Exam, error) {
	query := `
		SELECT id, type, title, description, is_published, created_at
		FROM exams
		WHERE is_published = TRUE
	`
	args := []any{}
	if examType != nil {
		query += ` AND type = $1`
		args = append(args, *examType)
	}
	query += ` ORDER BY created_at DESC`

	rows, err := r.pool.Query(ctx, query, args...)
	if err != nil {
		return nil, fmt.Errorf("list exams: %w", err)
	}
	defer rows.Close()

	var exams []domain.Exam
	for rows.Next() {
		var e domain.Exam
		if err := rows.Scan(&e.ID, &e.Type, &e.Title, &e.Description, &e.IsPublished, &e.CreatedAt); err != nil {
			return nil, err
		}
		exams = append(exams, e)
	}
	return exams, rows.Err()
}

func (r *ExamRepository) GetQuestionsByModule(ctx context.Context, examID uuid.UUID, module domain.ModuleType) ([]domain.Question, error) {
	query := `
		SELECT id, exam_id, module, position, prompt_text, passage_text, audio_url, options, correct_option, points, cefr_level
		FROM questions
		WHERE exam_id = $1 AND module = $2
		ORDER BY position ASC
	`
	rows, err := r.pool.Query(ctx, query, examID, module)
	if err != nil {
		return nil, fmt.Errorf("get questions: %w", err)
	}
	defer rows.Close()

	var questions []domain.Question
	for rows.Next() {
		var q domain.Question
		var rawOptions []byte
		if err := rows.Scan(
			&q.ID, &q.ExamID, &q.Module, &q.Position,
			&q.PromptText, &q.PassageText, &q.AudioURL,
			&rawOptions, &q.CorrectOption, &q.Points, &q.CEFRLevel,
		); err != nil {
			return nil, err
		}
		if len(rawOptions) > 0 {
			_ = json.Unmarshal(rawOptions, &q.Options)
		}
		questions = append(questions, q)
	}
	return questions, rows.Err()
}

func (r *ExamRepository) CreateAttempt(ctx context.Context, userID, examID uuid.UUID, module domain.ModuleType, duration time.Duration) (*domain.Attempt, error) {
	now := time.Now().UTC()
	expiresAt := now.Add(duration)

	query := `
		INSERT INTO attempts (user_id, exam_id, module, status, started_at, expires_at)
		VALUES ($1, $2, $3, 'IN_PROGRESS', $4, $5)
		RETURNING id, user_id, exam_id, module, status, started_at, expires_at
	`
	var a domain.Attempt
	err := r.pool.QueryRow(ctx, query, userID, examID, module, now, expiresAt).Scan(
		&a.ID, &a.UserID, &a.ExamID, &a.Module, &a.Status, &a.StartedAt, &a.ExpiresAt,
	)
	if err != nil {
		return nil, fmt.Errorf("create attempt: %w", err)
	}
	return &a, nil
}

type AttemptAnswer struct {
	QuestionID     uuid.UUID `json:"question_id"`
	SelectedOption *int      `json:"selected_option,omitempty"`
	TextResponse   *string   `json:"text_response,omitempty"`
}

func (r *ExamRepository) GetAttemptByID(ctx context.Context, attemptID uuid.UUID) (*domain.Attempt, error) {
	query := `
		SELECT id, user_id, exam_id, module, status, started_at, expires_at, submitted_at, raw_score, nclc_level
		FROM attempts
		WHERE id = $1
	`
	var a domain.Attempt
	err := r.pool.QueryRow(ctx, query, attemptID).Scan(
		&a.ID, &a.UserID, &a.ExamID, &a.Module, &a.Status,
		&a.StartedAt, &a.ExpiresAt, &a.SubmittedAt, &a.RawScore, &a.NCLCLevel,
	)
	if err != nil {
		return nil, fmt.Errorf("get attempt: %w", err)
	}
	return &a, nil
}

func (r *ExamRepository) UpsertAnswer(ctx context.Context, attemptID uuid.UUID, ans AttemptAnswer) error {
	query := `
		INSERT INTO attempt_responses (attempt_id, question_id, selected_option, text_response)
		VALUES ($1, $2, $3, $4)
		ON CONFLICT (attempt_id, question_id)
		DO UPDATE SET
			selected_option = EXCLUDED.selected_option,
			text_response = EXCLUDED.text_response
	`
	_, err := r.pool.Exec(ctx, query, attemptID, ans.QuestionID, ans.SelectedOption, ans.TextResponse)
	if err != nil {
		return fmt.Errorf("upsert answer: %w", err)
	}
	return nil
}

func (r *ExamRepository) GradeAndSubmitAttempt(ctx context.Context, attemptID uuid.UUID, nclcMapper func(domain.ExamType, domain.ModuleType, int) int) (*domain.Attempt, error) {
	tx, err := r.pool.Begin(ctx)
	if err != nil {
		return nil, err
	}
	defer tx.Rollback(ctx)

	var examType domain.ExamType
	var module domain.ModuleType
	var status string
	err = tx.QueryRow(ctx, `
		SELECT e.type, a.module, a.status
		FROM attempts a
		JOIN exams e ON e.id = a.exam_id
		WHERE a.id = $1
		FOR UPDATE
	`, attemptID).Scan(&examType, &module, &status)
	if err != nil {
		return nil, fmt.Errorf("lock attempt: %w", err)
	}
	if status == "SUBMITTED" {
		return nil, fmt.Errorf("attempt already submitted")
	}

	_, err = tx.Exec(ctx, `
		UPDATE attempt_responses ar
		SET is_correct = (ar.selected_option IS NOT NULL AND ar.selected_option = q.correct_option)
		FROM questions q
		WHERE ar.question_id = q.id AND ar.attempt_id = $1
	`, attemptID)
	if err != nil {
		return nil, fmt.Errorf("evaluate responses: %w", err)
	}

	var rawScore int
	err = tx.QueryRow(ctx, `
		SELECT COALESCE(SUM(q.points), 0)
		FROM attempt_responses ar
		JOIN questions q ON ar.question_id = q.id
		WHERE ar.attempt_id = $1 AND ar.is_correct = TRUE
	`, attemptID).Scan(&rawScore)
	if err != nil {
		return nil, fmt.Errorf("sum score: %w", err)
	}

	nclcLevel := nclcMapper(examType, module, rawScore)
	now := time.Now().UTC()

	var updated domain.Attempt
	err = tx.QueryRow(ctx, `
		UPDATE attempts
		SET status = 'SUBMITTED', submitted_at = $2, raw_score = $3, nclc_level = $4
		WHERE id = $1
		RETURNING id, user_id, exam_id, module, status, started_at, expires_at, submitted_at, raw_score, nclc_level
	`, attemptID, now, rawScore, nclcLevel).Scan(
		&updated.ID, &updated.UserID, &updated.ExamID, &updated.Module,
		&updated.Status, &updated.StartedAt, &updated.ExpiresAt,
		&updated.SubmittedAt, &updated.RawScore, &updated.NCLCLevel,
	)
	if err != nil {
		return nil, fmt.Errorf("finalize attempt: %w", err)
	}

	if err := tx.Commit(ctx); err != nil {
		return nil, err
	}
	return &updated, nil
}

func (r *ExamRepository) GetRandomQuestionsByLevel(
	ctx context.Context,
	examID uuid.UUID,
	module domain.ModuleType,
	level string,
	limit int,
) ([]domain.Question, error) {
	query := `
		SELECT id, exam_id, module, position, prompt_text, passage_text, audio_url, options, points, cefr_level
		FROM questions
		WHERE exam_id = $1 AND module = $2 AND cefr_level = $3
		ORDER BY RANDOM()
		LIMIT $4
	`
	rows, err := r.pool.Query(ctx, query, examID, module, level, limit)
	if err != nil {
		return nil, fmt.Errorf("get random questions by level: %w", err)
	}
	defer rows.Close()

	var questions []domain.Question
	for rows.Next() {
		var q domain.Question
		var rawOptions []byte
		if err := rows.Scan(
			&q.ID, &q.ExamID, &q.Module, &q.Position,
			&q.PromptText, &q.PassageText, &q.AudioURL,
			&rawOptions, &q.Points, &q.CEFRLevel,
		); err != nil {
			return nil, err
		}
		if len(rawOptions) > 0 {
			_ = json.Unmarshal(rawOptions, &q.Options)
		}
		questions = append(questions, q)
	}
	return questions, rows.Err()
}

func (r *ExamRepository) CreateAttemptWithLevel(
	ctx context.Context,
	userID, examID uuid.UUID,
	module domain.ModuleType,
	cefrLevel string,
	questionCount int,
	duration time.Duration,
) (*domain.Attempt, error) {
	tx, err := r.pool.Begin(ctx)
	if err != nil {
		return nil, err
	}
	defer tx.Rollback(ctx)

	now := time.Now().UTC()
	expiresAt := now.Add(duration)

	var a domain.Attempt
	err = tx.QueryRow(ctx, `
		INSERT INTO attempts (user_id, exam_id, module, cefr_level, status, started_at, expires_at)
		VALUES ($1, $2, $3, $4, 'IN_PROGRESS', $5, $6)
		RETURNING id, user_id, exam_id, module, status, started_at, expires_at
	`, userID, examID, module, cefrLevel, now, expiresAt).Scan(
		&a.ID, &a.UserID, &a.ExamID, &a.Module, &a.Status, &a.StartedAt, &a.ExpiresAt,
	)
	if err != nil {
		return nil, fmt.Errorf("create attempt with level: %w", err)
	}

	// Snapshot the sampled question IDs for this attempt
	_, err = tx.Exec(ctx, `
		INSERT INTO attempt_questions (attempt_id, question_id, position)
		SELECT $1, id, ROW_NUMBER() OVER (ORDER BY RANDOM())
		FROM (
			SELECT id
			FROM questions
			WHERE exam_id = $2 AND module = $3 AND cefr_level = $4
			ORDER BY RANDOM()
			LIMIT $5
		) sampled
	`, a.ID, examID, module, cefrLevel, questionCount)
	if err != nil {
		return nil, fmt.Errorf("snapshot attempt questions: %w", err)
	}

	if err := tx.Commit(ctx); err != nil {
		return nil, err
	}
	return &a, nil
}
