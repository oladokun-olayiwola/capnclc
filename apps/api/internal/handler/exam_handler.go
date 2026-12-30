package handler

import (
	"encoding/json"
	"net/http"
	"strconv"
	"time"

	"github.com/go-chi/chi/v5"
	"github.com/google/uuid"
	"github.com/oladokun-olayiwola/capnclc/apps/api/internal/domain"
	"github.com/oladokun-olayiwola/capnclc/apps/api/internal/repository"
	"github.com/oladokun-olayiwola/capnclc/apps/api/internal/scoring"
)

type ExamHandler struct {
	repo *repository.ExamRepository
}

func NewExamHandler(repo *repository.ExamRepository) *ExamHandler {
	return &ExamHandler{repo: repo}
}

func (h *ExamHandler) Routes() chi.Router {
	r := chi.NewRouter()
	r.Get("/", h.ListExams)
	r.Get("/{examID}/modules/{module}/questions", h.GetModuleQuestions)
	r.Post("/{examID}/modules/{module}/attempts", h.StartAttempt)
	r.Patch("/attempts/{attemptID}/answers", h.SaveAnswer)
	r.Post("/attempts/{attemptID}/submit", h.SubmitAttempt)
	return r
}

func (h *ExamHandler) ListExams(w http.ResponseWriter, r *http.Request) {
	var examType *domain.ExamType
	if t := r.URL.Query().Get("type"); t != "" {
		et := domain.ExamType(t)
		examType = &et
	}

	exams, err := h.repo.ListPublishedExams(r.Context(), examType)
	if err != nil {
		writeError(w, http.StatusInternalServerError, err.Error())
		return
	}
	writeJSON(w, http.StatusOK, exams)
}

func (h *ExamHandler) GetModuleQuestions(w http.ResponseWriter, r *http.Request) {
	examID, err := uuid.Parse(chi.URLParam(r, "examID"))
	if err != nil {
		writeError(w, http.StatusBadRequest, "invalid exam_id")
		return
	}
	module := domain.ModuleType(chi.URLParam(r, "module"))

	level := r.URL.Query().Get("level")
	if level == "" {
		level = "A1"
	}

	limit := 5
	if rawLimit := r.URL.Query().Get("limit"); rawLimit != "" {
		if parsed, err := strconv.Atoi(rawLimit); err == nil && parsed > 0 {
			limit = parsed
		}
	}

	questions, err := h.repo.GetRandomQuestionsByLevel(r.Context(), examID, module, level, limit)
	if err != nil {
		writeError(w, http.StatusInternalServerError, err.Error())
		return
	}
	writeJSON(w, http.StatusOK, questions)
}

type StartAttemptRequest struct {
	UserID        uuid.UUID       `json:"user_id"` // Temporary until JWT auth middleware is wired
	Exam          domain.ExamType `json:"exam"`
	CEFRLevel     string          `json:"cefr_level"`
	QuestionCount int             `json:"question_count"`
}

func (h *ExamHandler) StartAttempt(w http.ResponseWriter, r *http.Request) {
	examID, err := uuid.Parse(chi.URLParam(r, "examID"))
	if err != nil {
		writeError(w, http.StatusBadRequest, "invalid exam_id")
		return
	}
	module := domain.ModuleType(chi.URLParam(r, "module"))

	var req StartAttemptRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		writeError(w, http.StatusBadRequest, "invalid request body")
		return
	}
	if req.CEFRLevel == "" {
		req.CEFRLevel = "A1"
	}
	if req.QuestionCount <= 0 {
		req.QuestionCount = 5
	}

	duration := moduleDuration(req.Exam, module)
	attempt, err := h.repo.CreateAttemptWithLevel(
		r.Context(),
		req.UserID,
		examID,
		module,
		req.CEFRLevel,
		req.QuestionCount,
		duration,
	)
	if err != nil {
		writeError(w, http.StatusInternalServerError, err.Error())
		return
	}
	writeJSON(w, http.StatusCreated, attempt)
}

func (h *ExamHandler) SaveAnswer(w http.ResponseWriter, r *http.Request) {
	attemptID, err := uuid.Parse(chi.URLParam(r, "attemptID"))
	if err != nil {
		writeError(w, http.StatusBadRequest, "invalid attempt_id")
		return
	}

	attempt, err := h.repo.GetAttemptByID(r.Context(), attemptID)
	if err != nil {
		writeError(w, http.StatusNotFound, "attempt not found")
		return
	}
	if attempt.Status != "IN_PROGRESS" || time.Now().UTC().After(attempt.ExpiresAt) {
		writeError(w, http.StatusForbidden, "attempt is closed or expired")
		return
	}

	var ans repository.AttemptAnswer
	if err := json.NewDecoder(r.Body).Decode(&ans); err != nil {
		writeError(w, http.StatusBadRequest, "invalid answer payload")
		return
	}

	if err := h.repo.UpsertAnswer(r.Context(), attemptID, ans); err != nil {
		writeError(w, http.StatusInternalServerError, err.Error())
		return
	}
	writeJSON(w, http.StatusOK, map[string]string{"status": "saved"})
}

func (h *ExamHandler) SubmitAttempt(w http.ResponseWriter, r *http.Request) {
	attemptID, err := uuid.Parse(chi.URLParam(r, "attemptID"))
	if err != nil {
		writeError(w, http.StatusBadRequest, "invalid attempt_id")
		return
	}

	result, err := h.repo.GradeAndSubmitAttempt(r.Context(), attemptID, func(exam domain.ExamType, mod domain.ModuleType, raw int) int {
		return scoring.ConvertToNCLC(exam, mod, raw).NCLCLevel
	})
	if err != nil {
		writeError(w, http.StatusBadRequest, err.Error())
		return
	}
	writeJSON(w, http.StatusOK, result)
}

func moduleDuration(exam domain.ExamType, mod domain.ModuleType) time.Duration {
	switch mod {
	case domain.ModuleListening:
		if exam == domain.ExamTCF {
			return 35 * time.Minute
		}
		return 40 * time.Minute
	case domain.ModuleReading, domain.ModuleWriting:
		return 60 * time.Minute
	case domain.ModuleSpeaking:
		return 15 * time.Minute
	default:
		return 60 * time.Minute
	}
}

func writeJSON(w http.ResponseWriter, status int, data any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(data)
}

func writeError(w http.ResponseWriter, status int, msg string) {
	writeJSON(w, status, map[string]string{"error": msg})
}
