package models

import "time"

type User struct {
	ID           int64     `json:"id" db:"id"`
	Email        string    `json:"email" db:"email"`
	PasswordHash string    `json:"-" db:"password_hash"`
	CreatedAt    time.Time `json:"created_at" db:"created_at"`
}

type Word struct {
	ID              int64     `json:"id" db:"id"`
	UserID          int64     `json:"user_id" db:"user_id"`
	GermanWord      string    `json:"german_word" db:"german_word"`
	Translation     string    `json:"translation" db:"translation"`
	ExampleSentence string    `json:"example_sentence" db:"example_sentence"`
	Difficulty      int       `json:"difficulty" db:"difficulty"` // 1=easy 2=medium 3=hard
	Learned         bool      `json:"learned" db:"learned"`
	CreatedAt       time.Time `json:"created_at" db:"created_at"`
}

type Review struct {
	WordID         int64     `json:"word_id" db:"word_id"`
	UserID         int64     `json:"user_id" db:"user_id"`
	LastReview     time.Time `json:"last_review" db:"last_review"`
	NextReview     time.Time `json:"next_review" db:"next_review"`
	CorrectStreak  int       `json:"correct_streak" db:"correct_streak"`
	TotalReviews   int       `json:"total_reviews" db:"total_reviews"`
	CorrectReviews int       `json:"correct_reviews" db:"correct_reviews"`
}

type Quiz struct {
	ID        int64     `json:"id" db:"id"`
	UserID    int64     `json:"user_id" db:"user_id"`
	WordID    int64     `json:"word_id" db:"word_id"`
	Question  string    `json:"question" db:"question"`
	OptionA   string    `json:"option_a" db:"option_a"`
	OptionB   string    `json:"option_b" db:"option_b"`
	OptionC   string    `json:"option_c" db:"option_c"`
	Answer    string    `json:"answer" db:"answer"`
	CreatedAt time.Time `json:"created_at" db:"created_at"`
}

type AIResult struct {
	ID         int64     `json:"id" db:"id"`
	WordID     *int64    `json:"word_id,omitempty" db:"word_id"`
	InputText  string    `json:"input_text" db:"input_text"`
	ResultJSON string    `json:"result_json" db:"result_json"`
	ResultType string    `json:"result_type" db:"result_type"` // sentence|grammar
	CreatedAt  time.Time `json:"created_at" db:"created_at"`
}

// ReviewRequest is the payload when submitting a review answer.
type ReviewRequest struct {
	Correct bool `json:"correct"`
}

// RegisterRequest is the payload for user registration.
type RegisterRequest struct {
	Email    string `json:"email"`
	Password string `json:"password"`
}

// LoginRequest is the payload for user login.
type LoginRequest struct {
	Email    string `json:"email"`
	Password string `json:"password"`
}

// AnalysisRequest is the payload for AI sentence analysis.
type AnalysisRequest struct {
	Text string `json:"text"`
	Mode string `json:"mode"` // "sentence" or "grammar"
}

// GenerateWordRequest is the payload for AI word generation.
type GenerateWordRequest struct {
	Difficulty int `json:"difficulty"` // 1=easy 2=medium 3=hard
}

// GenerateWordResponse mirrors the Python AI service response.
type GenerateWordResponse struct {
	GermanWord      string `json:"german_word"`
	Translation     string `json:"translation"`
	ExampleSentence string `json:"example_sentence"`
	Notes           string `json:"notes"`
}

// AuditLog represents an audit log entry for compliance tracking.
type AuditLog struct {
	ID           int64     `json:"id" db:"id"`
	UserID       int64     `json:"user_id" db:"user_id"`
	Action       string    `json:"action" db:"action"`               // login, logout, create_word, etc.
	ResourceType string    `json:"resource_type" db:"resource_type"` // user, word, review, etc.
	ResourceID   *int64    `json:"resource_id,omitempty" db:"resource_id"`
	Changes      *string   `json:"changes,omitempty" db:"changes"` // JSON diff
	IPAddress    string    `json:"ip_address" db:"ip_address"`
	UserAgent    *string   `json:"user_agent,omitempty" db:"user_agent"`
	StatusCode   int       `json:"status_code" db:"status_code"`
	CreatedAt    time.Time `json:"created_at" db:"created_at"`
}

// AnalyticsSnapshot represents daily aggregated analytics.
type AnalyticsSnapshot struct {
	ID              int64     `json:"id" db:"id"`
	Date            string    `json:"date" db:"date"` // YYYY-MM-DD
	TotalUsers      int       `json:"total_users" db:"total_users"`
	ActiveUsers     int       `json:"active_users" db:"active_users"`
	TotalWordsAdded int       `json:"total_words_added" db:"total_words_added"`
	TotalReviews    int       `json:"total_reviews" db:"total_reviews"`
	AvgSuccessRate  float64   `json:"avg_success_rate" db:"avg_success_rate"`
	TotalQuizzes    int       `json:"total_quizzes" db:"total_quizzes"`
	TotalAIRequests int       `json:"total_ai_requests" db:"total_ai_requests"`
	CreatedAt       time.Time `json:"created_at" db:"created_at"`
}

// UserStats represents user-level learning statistics.
type UserStats struct {
	UserID         int64   `json:"user_id"`
	TotalWords     int     `json:"total_words"`
	LearnedWords   int     `json:"learned_words"`
	DueReviews     int     `json:"due_reviews"`
	AvgSuccessRate float64 `json:"avg_success_rate"`
	TotalQuizzes   int     `json:"total_quizzes"`
	StreakDays     int     `json:"streak_days"` // Consecutive days with reviews
}
