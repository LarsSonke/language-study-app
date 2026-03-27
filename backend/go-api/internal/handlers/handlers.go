package handlers

import (
	"bytes"
	"database/sql"
	"encoding/json"
	"io"
	"net/http"
	"os"
	"strconv"
	"time"

	"github.com/go-chi/chi/v5"
	"github.com/golang-jwt/jwt/v5"
	"golang.org/x/crypto/bcrypt"

	apimiddleware "github.com/yourname/german-learning/api/internal/middleware"
	"github.com/yourname/german-learning/api/internal/models"
	"github.com/yourname/german-learning/api/internal/repository"
)

// Handler holds application dependencies.
type Handler struct {
	repo *repository.Repository
}

func New(repo *repository.Repository) *Handler {
	return &Handler{repo: repo}
}

// ---- helpers ----

func writeJSON(w http.ResponseWriter, status int, v interface{}) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	json.NewEncoder(w).Encode(v)
}

func errorJSON(w http.ResponseWriter, status int, msg string) {
	writeJSON(w, status, map[string]string{"error": msg})
}

// ---- Auth ----

func (h *Handler) Register(w http.ResponseWriter, r *http.Request) {
	var req models.RegisterRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		errorJSON(w, http.StatusBadRequest, "invalid request body")
		return
	}
	if req.Email == "" || len(req.Password) < 8 {
		errorJSON(w, http.StatusBadRequest, "email required and password must be at least 8 characters")
		return
	}

	hash, err := bcrypt.GenerateFromPassword([]byte(req.Password), bcrypt.DefaultCost)
	if err != nil {
		errorJSON(w, http.StatusInternalServerError, "server error")
		return
	}

	user, err := h.repo.CreateUser(req.Email, string(hash))
	if err != nil {
		errorJSON(w, http.StatusConflict, "email already registered")
		return
	}

	writeJSON(w, http.StatusCreated, map[string]interface{}{
		"id":    user.ID,
		"email": user.Email,
	})
}

func (h *Handler) Login(w http.ResponseWriter, r *http.Request) {
	var req models.LoginRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		errorJSON(w, http.StatusBadRequest, "invalid request body")
		return
	}

	user, err := h.repo.GetUserByEmail(req.Email)
	if err != nil {
		errorJSON(w, http.StatusUnauthorized, "invalid credentials")
		return
	}

	if err := bcrypt.CompareHashAndPassword([]byte(user.PasswordHash), []byte(req.Password)); err != nil {
		errorJSON(w, http.StatusUnauthorized, "invalid credentials")
		return
	}

	token := jwt.NewWithClaims(jwt.SigningMethodHS256, jwt.MapClaims{
		"sub": user.ID,
		"exp": time.Now().Add(24 * time.Hour).Unix(),
	})
	signed, err := token.SignedString([]byte(os.Getenv("JWT_SECRET")))
	if err != nil {
		errorJSON(w, http.StatusInternalServerError, "server error")
		return
	}

	writeJSON(w, http.StatusOK, map[string]string{"token": signed})
}

// ---- Words ----

func (h *Handler) ListWords(w http.ResponseWriter, r *http.Request) {
	uid := apimiddleware.GetUserID(r)
	words, err := h.repo.ListWords(uid)
	if err != nil {
		errorJSON(w, http.StatusInternalServerError, "could not fetch words")
		return
	}
	if words == nil {
		words = []models.Word{}
	}
	writeJSON(w, http.StatusOK, words)
}

func (h *Handler) GetWord(w http.ResponseWriter, r *http.Request) {
	uid := apimiddleware.GetUserID(r)
	id, err := strconv.ParseInt(chi.URLParam(r, "id"), 10, 64)
	if err != nil {
		errorJSON(w, http.StatusBadRequest, "invalid word id")
		return
	}
	word, err := h.repo.GetWord(id, uid)
	if err == sql.ErrNoRows {
		errorJSON(w, http.StatusNotFound, "word not found")
		return
	}
	if err != nil {
		errorJSON(w, http.StatusInternalServerError, "server error")
		return
	}
	writeJSON(w, http.StatusOK, word)
}

func (h *Handler) CreateWord(w http.ResponseWriter, r *http.Request) {
	uid := apimiddleware.GetUserID(r)
	var word models.Word
	if err := json.NewDecoder(r.Body).Decode(&word); err != nil {
		errorJSON(w, http.StatusBadRequest, "invalid request body")
		return
	}
	if word.GermanWord == "" || word.Translation == "" {
		errorJSON(w, http.StatusBadRequest, "german_word and translation are required")
		return
	}
	if word.Difficulty < 1 || word.Difficulty > 3 {
		word.Difficulty = 1
	}
	word.UserID = uid

	created, err := h.repo.CreateWord(&word)
	if err != nil {
		errorJSON(w, http.StatusInternalServerError, "could not create word")
		return
	}
	writeJSON(w, http.StatusCreated, created)
}

func (h *Handler) UpdateWord(w http.ResponseWriter, r *http.Request) {
	uid := apimiddleware.GetUserID(r)
	id, err := strconv.ParseInt(chi.URLParam(r, "id"), 10, 64)
	if err != nil {
		errorJSON(w, http.StatusBadRequest, "invalid word id")
		return
	}
	var word models.Word
	if err := json.NewDecoder(r.Body).Decode(&word); err != nil {
		errorJSON(w, http.StatusBadRequest, "invalid request body")
		return
	}
	word.ID = id
	word.UserID = uid
	if err := h.repo.UpdateWord(&word); err != nil {
		errorJSON(w, http.StatusInternalServerError, "could not update word")
		return
	}
	writeJSON(w, http.StatusOK, word)
}

func (h *Handler) DeleteWord(w http.ResponseWriter, r *http.Request) {
	uid := apimiddleware.GetUserID(r)
	id, err := strconv.ParseInt(chi.URLParam(r, "id"), 10, 64)
	if err != nil {
		errorJSON(w, http.StatusBadRequest, "invalid word id")
		return
	}
	if err := h.repo.DeleteWord(id, uid); err != nil {
		errorJSON(w, http.StatusInternalServerError, "could not delete word")
		return
	}
	w.WriteHeader(http.StatusNoContent)
}

// ---- Spaced Repetition ----

func (h *Handler) GetDueReviews(w http.ResponseWriter, r *http.Request) {
	uid := apimiddleware.GetUserID(r)
	words, err := h.repo.GetDueReviews(uid)
	if err != nil {
		errorJSON(w, http.StatusInternalServerError, "server error")
		return
	}
	if words == nil {
		words = []models.Word{}
	}
	writeJSON(w, http.StatusOK, words)
}

func (h *Handler) SubmitReview(w http.ResponseWriter, r *http.Request) {
	uid := apimiddleware.GetUserID(r)
	wordID, err := strconv.ParseInt(chi.URLParam(r, "wordID"), 10, 64)
	if err != nil {
		errorJSON(w, http.StatusBadRequest, "invalid word id")
		return
	}
	var req models.ReviewRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		errorJSON(w, http.StatusBadRequest, "invalid request body")
		return
	}
	if err := h.repo.UpdateReview(wordID, uid, req.Correct); err != nil {
		errorJSON(w, http.StatusInternalServerError, "could not update review")
		return
	}
	writeJSON(w, http.StatusOK, map[string]string{"status": "updated"})
}

// ---- Quiz ----

func (h *Handler) GenerateQuiz(w http.ResponseWriter, r *http.Request) {
	uid := apimiddleware.GetUserID(r)
	words, err := h.repo.ListWords(uid)
	if err != nil || len(words) < 3 {
		errorJSON(w, http.StatusBadRequest, "need at least 3 words to generate a quiz")
		return
	}

	// Pick a random word as the correct answer (simple: use first due review word)
	due, _ := h.repo.GetDueReviews(uid)
	var target models.Word
	if len(due) > 0 {
		target = due[0]
	} else {
		target = words[0]
	}

	// Build distractor pool (different words)
	var distractors []string
	for _, w := range words {
		if w.ID != target.ID {
			distractors = append(distractors, w.Translation)
			if len(distractors) == 2 {
				break
			}
		}
	}
	if len(distractors) < 2 {
		errorJSON(w, http.StatusBadRequest, "not enough words for quiz distractors")
		return
	}

	quiz := map[string]interface{}{
		"word_id":  target.ID,
		"question": "What is the translation of: " + target.GermanWord + "?",
		"options": map[string]string{
			"A": target.Translation,
			"B": distractors[0],
			"C": distractors[1],
		},
		"answer": "A",
	}
	writeJSON(w, http.StatusOK, quiz)
}

// ---- AI Analysis ----

func (h *Handler) AnalyzeSentence(w http.ResponseWriter, r *http.Request) {
	var req models.AnalysisRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		errorJSON(w, http.StatusBadRequest, "invalid request body")
		return
	}
	if req.Text == "" {
		errorJSON(w, http.StatusBadRequest, "text is required")
		return
	}

	aiURL := os.Getenv("AI_SERVICE_URL")
	if aiURL == "" {
		aiURL = "http://ai:8001"
	}

	endpoint := aiURL + "/analyze-sentence"
	payload, _ := json.Marshal(req)

	resp, err := http.Post(endpoint, "application/json", bytes.NewReader(payload)) //nolint:gosec
	if err != nil {
		errorJSON(w, http.StatusBadGateway, "AI service unavailable")
		return
	}
	defer resp.Body.Close()

	body, _ := io.ReadAll(resp.Body)

	// Persist result asynchronously (best-effort)
	go func() {
		h.repo.SaveAIResult(&models.AIResult{
			InputText:  req.Text,
			ResultJSON: string(body),
			ResultType: req.Mode,
		})
	}()

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(resp.StatusCode)
	w.Write(body)
}

// ---- Generate Word ----

func (h *Handler) GenerateWord(w http.ResponseWriter, r *http.Request) {
	uid := apimiddleware.GetUserID(r)

	var req models.GenerateWordRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		errorJSON(w, http.StatusBadRequest, "invalid request body")
		return
	}
	if req.Difficulty < 1 || req.Difficulty > 3 {
		req.Difficulty = 1
	}

	aiURL := os.Getenv("AI_SERVICE_URL")
	if aiURL == "" {
		aiURL = "http://localhost:8001"
	}

	payload, _ := json.Marshal(req)
	resp, err := http.Post(aiURL+"/generate-word", "application/json", bytes.NewReader(payload)) //nolint:gosec
	if err != nil {
		errorJSON(w, http.StatusBadGateway, "AI service unavailable")
		return
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		body, _ := io.ReadAll(resp.Body)
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(resp.StatusCode)
		w.Write(body) //nolint:errcheck
		return
	}

	var generated models.GenerateWordResponse
	if err := json.NewDecoder(resp.Body).Decode(&generated); err != nil {
		errorJSON(w, http.StatusBadGateway, "invalid AI response")
		return
	}

	word := &models.Word{
		UserID:          uid,
		GermanWord:      generated.GermanWord,
		Translation:     generated.Translation,
		ExampleSentence: generated.ExampleSentence,
		Difficulty:      req.Difficulty,
	}

	created, err := h.repo.CreateWord(word)
	if err != nil {
		errorJSON(w, http.StatusInternalServerError, "could not save word")
		return
	}
	writeJSON(w, http.StatusCreated, created)
}

// ---- Dashboard ----

func (h *Handler) GetDashboard(w http.ResponseWriter, r *http.Request) {
	uid := apimiddleware.GetUserID(r)
	stats, err := h.repo.GetDashboard(uid)
	if err != nil {
		errorJSON(w, http.StatusInternalServerError, "server error")
		return
	}
	writeJSON(w, http.StatusOK, stats)
}

// ---- Analytics ----

// GetAnalytics returns platform-wide analytics (admin endpoint).
func (h *Handler) GetAnalytics(w http.ResponseWriter, r *http.Request) {
	startDate := r.URL.Query().Get("start_date")
	endDate := r.URL.Query().Get("end_date")

	if startDate == "" {
		startDate = time.Now().AddDate(0, 0, -7).Format("2006-01-02")
	}
	if endDate == "" {
		endDate = time.Now().Format("2006-01-02")
	}

	snapshots, err := h.repo.GetAnalyticsTrend(startDate, endDate)
	if err != nil {
		errorJSON(w, http.StatusInternalServerError, "could not fetch analytics")
		return
	}
	if snapshots == nil {
		snapshots = []models.AnalyticsSnapshot{}
	}
	writeJSON(w, http.StatusOK, map[string]interface{}{
		"start_date": startDate,
		"end_date":   endDate,
		"data":       snapshots,
	})
}

// GetUserAnalytics returns user-specific learning analytics.
func (h *Handler) GetUserAnalytics(w http.ResponseWriter, r *http.Request) {
	uid := apimiddleware.GetUserID(r)
	stats, err := h.repo.GetUserStats(uid)
	if err != nil {
		errorJSON(w, http.StatusInternalServerError, "could not fetch user analytics")
		return
	}
	writeJSON(w, http.StatusOK, stats)
}

// GetAuditLog returns audit logs for the current user.
func (h *Handler) GetAuditLog(w http.ResponseWriter, r *http.Request) {
	uid := apimiddleware.GetUserID(r)

	limitStr := r.URL.Query().Get("limit")
	offsetStr := r.URL.Query().Get("offset")

	limit := 50
	offset := 0
	if l, err := strconv.Atoi(limitStr); err == nil && l > 0 && l <= 500 {
		limit = l
	}
	if o, err := strconv.Atoi(offsetStr); err == nil && o >= 0 {
		offset = o
	}

	logs, err := h.repo.GetAuditLogs(uid, limit, offset)
	if err != nil {
		errorJSON(w, http.StatusInternalServerError, "could not fetch audit logs")
		return
	}
	if logs == nil {
		logs = []models.AuditLog{}
	}
	writeJSON(w, http.StatusOK, map[string]interface{}{
		"limit":  limit,
		"offset": offset,
		"logs":   logs,
	})
}
