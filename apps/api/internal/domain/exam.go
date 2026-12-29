package domain

import (
	"time"

	"github.com/google/uuid"
)

type ExamType string

const (
	ExamTEF ExamType = "TEF"
	ExamTCF ExamType = "TCF"
)

type ModuleType string

const (
	ModuleListening ModuleType = "LISTENING"
	ModuleReading   ModuleType = "READING"
	ModuleWriting   ModuleType = "WRITING"
	ModuleSpeaking  ModuleType = "SPEAKING"
)

type Exam struct {
	ID          uuid.UUID `json:"id"`
	Type        ExamType  `json:"type"`
	Title       string    `json:"title"`
	Description string    `json:"description"`
	IsPublished bool      `json:"is_published"`
	CreatedAt   time.Time `json:"created_at"`
}

type Question struct {
	ID            uuid.UUID  `json:"id"`
	ExamID        uuid.UUID  `json:"exam_id"`
	Module        ModuleType `json:"module"`
	Position      int        `json:"position"`
	PromptText    string     `json:"prompt_text"`
	PassageText   *string    `json:"passage_text,omitempty"`
	AudioURL      *string    `json:"audio_url,omitempty"`
	Options       []string   `json:"options,omitempty"` // Empty for Writing/Speaking
	CorrectOption *int       `json:"-"`                 // Hidden from JSON responses
	Points        int        `json:"points"`
	CEFRLevel     string     `json:"cefr_level"` // A1, A2, B1, B2, C1, C2
}

type Attempt struct {
	ID          uuid.UUID  `json:"id"`
	UserID      uuid.UUID  `json:"user_id"`
	ExamID      uuid.UUID  `json:"exam_id"`
	Module      ModuleType `json:"module"`
	Status      string     `json:"status"` // IN_PROGRESS, SUBMITTED
	StartedAt   time.Time  `json:"started_at"`
	ExpiresAt   time.Time  `json:"expires_at"`
	SubmittedAt *time.Time `json:"submitted_at,omitempty"`
	RawScore    *int       `json:"raw_score,omitempty"`
	NCLCLevel   *int       `json:"nclc_level,omitempty"`
}
