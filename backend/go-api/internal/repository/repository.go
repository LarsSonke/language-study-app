package repository

import (
	"database/sql"
	"fmt"
	"os"
	"time"

	_ "github.com/go-sql-driver/mysql"
	"github.com/yourname/german-learning/api/internal/models"
)

// DB wraps *sql.DB.
type DB struct {
	*sql.DB
}

// Connect opens a MariaDB connection using environment variables.
func Connect() (*sql.DB, error) {
	host := os.Getenv("DB_HOST")
	port := os.Getenv("DB_PORT")
	name := os.Getenv("DB_NAME")
	user := os.Getenv("DB_USER")
	pass := os.Getenv("DB_PASSWORD")

	dsn := fmt.Sprintf("%s:%s@tcp(%s:%s)/%s?parseTime=true&charset=utf8mb4",
		user, pass, host, port, name)

	db, err := sql.Open("mysql", dsn)
	if err != nil {
		return nil, err
	}

	db.SetMaxOpenConns(25)
	db.SetMaxIdleConns(5)
	db.SetConnMaxLifetime(5 * time.Minute)

	if err := db.Ping(); err != nil {
		return nil, err
	}
	return db, nil
}

// Repository holds the database connection.
type Repository struct {
	db *sql.DB
}

func New(db *sql.DB) *Repository {
	return &Repository{db: db}
}

// ---- Users ----

func (r *Repository) CreateUser(email, passwordHash string) (*models.User, error) {
	res, err := r.db.Exec(
		"INSERT INTO users (email, password_hash) VALUES (?, ?)",
		email, passwordHash,
	)
	if err != nil {
		return nil, err
	}
	id, _ := res.LastInsertId()
	return &models.User{ID: id, Email: email}, nil
}

func (r *Repository) GetUserByEmail(email string) (*models.User, error) {
	u := &models.User{}
	err := r.db.QueryRow(
		"SELECT id, email, password_hash, created_at FROM users WHERE email = ?", email,
	).Scan(&u.ID, &u.Email, &u.PasswordHash, &u.CreatedAt)
	if err != nil {
		return nil, err
	}
	return u, nil
}

// ---- Words ----

func (r *Repository) ListWords(userID int64) ([]models.Word, error) {
	rows, err := r.db.Query(
		`SELECT id, user_id, german_word, translation, example_sentence,
		        difficulty, learned, created_at
		 FROM words WHERE user_id = ? ORDER BY created_at DESC`,
		userID,
	)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var words []models.Word
	for rows.Next() {
		var w models.Word
		if err := rows.Scan(&w.ID, &w.UserID, &w.GermanWord, &w.Translation,
			&w.ExampleSentence, &w.Difficulty, &w.Learned, &w.CreatedAt); err != nil {
			return nil, err
		}
		words = append(words, w)
	}
	return words, rows.Err()
}

func (r *Repository) GetWord(id, userID int64) (*models.Word, error) {
	w := &models.Word{}
	err := r.db.QueryRow(
		`SELECT id, user_id, german_word, translation, example_sentence,
		        difficulty, learned, created_at
		 FROM words WHERE id = ? AND user_id = ?`,
		id, userID,
	).Scan(&w.ID, &w.UserID, &w.GermanWord, &w.Translation,
		&w.ExampleSentence, &w.Difficulty, &w.Learned, &w.CreatedAt)
	if err != nil {
		return nil, err
	}
	return w, nil
}

func (r *Repository) CreateWord(w *models.Word) (*models.Word, error) {
	res, err := r.db.Exec(
		`INSERT INTO words (user_id, german_word, translation, example_sentence, difficulty)
		 VALUES (?, ?, ?, ?, ?)`,
		w.UserID, w.GermanWord, w.Translation, w.ExampleSentence, w.Difficulty,
	)
	if err != nil {
		return nil, err
	}
	w.ID, _ = res.LastInsertId()

	// Initialise spaced-repetition row
	_, _ = r.db.Exec(
		`INSERT INTO reviews (word_id, user_id, next_review) VALUES (?, ?, NOW())`,
		w.ID, w.UserID,
	)
	return w, nil
}

func (r *Repository) UpdateWord(w *models.Word) error {
	_, err := r.db.Exec(
		`UPDATE words SET german_word=?, translation=?, example_sentence=?,
		 difficulty=?, learned=? WHERE id=? AND user_id=?`,
		w.GermanWord, w.Translation, w.ExampleSentence,
		w.Difficulty, w.Learned, w.ID, w.UserID,
	)
	return err
}

func (r *Repository) DeleteWord(id, userID int64) error {
	_, err := r.db.Exec("DELETE FROM words WHERE id=? AND user_id=?", id, userID)
	return err
}

// ---- Spaced Repetition ----

func (r *Repository) GetDueReviews(userID int64) ([]models.Word, error) {
	rows, err := r.db.Query(
		`SELECT w.id, w.user_id, w.german_word, w.translation, w.example_sentence,
		        w.difficulty, w.learned, w.created_at
		 FROM words w
		 JOIN reviews rv ON rv.word_id = w.id AND rv.user_id = w.user_id
		 WHERE w.user_id = ? AND rv.next_review <= NOW() AND w.learned = 0
		 ORDER BY rv.next_review ASC
		 LIMIT 20`,
		userID,
	)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var words []models.Word
	for rows.Next() {
		var w models.Word
		if err := rows.Scan(&w.ID, &w.UserID, &w.GermanWord, &w.Translation,
			&w.ExampleSentence, &w.Difficulty, &w.Learned, &w.CreatedAt); err != nil {
			return nil, err
		}
		words = append(words, w)
	}
	return words, rows.Err()
}

// UpdateReview implements a simple SM-2-inspired interval calculation.
func (r *Repository) UpdateReview(wordID, userID int64, correct bool) error {
	var streak, total, correctCount int
	err := r.db.QueryRow(
		`SELECT correct_streak, total_reviews, correct_reviews
		 FROM reviews WHERE word_id=? AND user_id=?`,
		wordID, userID,
	).Scan(&streak, &total, &correctCount)
	if err != nil {
		return err
	}

	total++
	if correct {
		streak++
		correctCount++
	} else {
		streak = 0
	}

	// Interval in hours: 24 * 2^streak (cap at 30 days), reset to 1h on wrong
	var intervalHours int
	if correct {
		intervalHours = 24 * (1 << streak) // 24, 48, 96 …
		if intervalHours > 24*30 {
			intervalHours = 24 * 30
		}
	} else {
		intervalHours = 1
	}

	_, err = r.db.Exec(
		`UPDATE reviews SET last_review=NOW(),
		 next_review=DATE_ADD(NOW(), INTERVAL ? HOUR),
		 correct_streak=?, total_reviews=?, correct_reviews=?
		 WHERE word_id=? AND user_id=?`,
		intervalHours, streak, total, correctCount, wordID, userID,
	)
	return err
}

// ---- Dashboard ----

type DashboardStats struct {
	TotalWords      int     `json:"total_words"`
	LearnedWords    int     `json:"learned_words"`
	DueReviews      int     `json:"due_reviews"`
	QuizSuccessRate float64 `json:"quiz_success_rate"`
}

func (r *Repository) GetDashboard(userID int64) (*DashboardStats, error) {
	stats := &DashboardStats{}

	r.db.QueryRow("SELECT COUNT(*) FROM words WHERE user_id=?", userID).Scan(&stats.TotalWords)
	r.db.QueryRow("SELECT COUNT(*) FROM words WHERE user_id=? AND learned=1", userID).Scan(&stats.LearnedWords)
	r.db.QueryRow(
		`SELECT COUNT(*) FROM reviews rv
		 JOIN words w ON w.id = rv.word_id
		 WHERE rv.user_id=? AND rv.next_review <= NOW() AND w.learned=0`,
		userID,
	).Scan(&stats.DueReviews)

	var total, correct int
	r.db.QueryRow(
		"SELECT total_reviews, correct_reviews FROM reviews WHERE user_id=? LIMIT 1",
		userID,
	).Scan(&total, &correct)
	if total > 0 {
		stats.QuizSuccessRate = float64(correct) / float64(total) * 100
	}

	return stats, nil
}

// ---- AI Results ----

func (r *Repository) SaveAIResult(res *models.AIResult) error {
	_, err := r.db.Exec(
		`INSERT INTO ai_results (word_id, input_text, result_json, result_type)
		 VALUES (?, ?, ?, ?)`,
		res.WordID, res.InputText, res.ResultJSON, res.ResultType,
	)
	return err
}

// ---- Audit Logging ----

func (r *Repository) LogAudit(log *models.AuditLog) error {
	_, err := r.db.Exec(
		`INSERT INTO audit_logs (user_id, action, resource_type, resource_id, changes, ip_address, user_agent, status_code)
		 VALUES (?, ?, ?, ?, ?, ?, ?, ?)`,
		log.UserID, log.Action, log.ResourceType, log.ResourceID, log.Changes,
		log.IPAddress, log.UserAgent, log.StatusCode,
	)
	return err
}

// GetAuditLogs retrieves audit logs for a specific user with pagination.
func (r *Repository) GetAuditLogs(userID int64, limit, offset int) ([]models.AuditLog, error) {
	rows, err := r.db.Query(
		`SELECT id, user_id, action, resource_type, resource_id, changes, ip_address, user_agent, status_code, created_at
		 FROM audit_logs
		 WHERE user_id = ?
		 ORDER BY created_at DESC
		 LIMIT ? OFFSET ?`,
		userID, limit, offset,
	)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var logs []models.AuditLog
	for rows.Next() {
		var log models.AuditLog
		if err := rows.Scan(&log.ID, &log.UserID, &log.Action, &log.ResourceType, &log.ResourceID,
			&log.Changes, &log.IPAddress, &log.UserAgent, &log.StatusCode, &log.CreatedAt); err != nil {
			return nil, err
		}
		logs = append(logs, log)
	}
	return logs, rows.Err()
}

// ---- Analytics ----

// GetOrCreateAnalyticsSnapshot retrieves or creates today's analytics snapshot.
func (r *Repository) GetOrCreateAnalyticsSnapshot(date string) (*models.AnalyticsSnapshot, error) {
	snapshot := &models.AnalyticsSnapshot{}
	err := r.db.QueryRow(
		`SELECT id, date, total_users, active_users, total_words_added, total_reviews, avg_success_rate, total_quizzes, total_ai_requests, created_at
		 FROM analytics_snapshots
		 WHERE date = ?`,
		date,
	).Scan(&snapshot.ID, &snapshot.Date, &snapshot.TotalUsers, &snapshot.ActiveUsers,
		&snapshot.TotalWordsAdded, &snapshot.TotalReviews, &snapshot.AvgSuccessRate,
		&snapshot.TotalQuizzes, &snapshot.TotalAIRequests, &snapshot.CreatedAt)

	if err == sql.ErrNoRows {
		// Create a new snapshot for today
		snapshot.Date = date
		snapshot.CreatedAt = time.Now()
		r.updateAnalyticsSnapshot(snapshot)
		return snapshot, nil
	}
	return snapshot, err
}

// updateAnalyticsSnapshot recalculates and updates the analytics snapshot from the database.
func (r *Repository) updateAnalyticsSnapshot(snapshot *models.AnalyticsSnapshot) error {
	// Count total users
	r.db.QueryRow("SELECT COUNT(*) FROM users").Scan(&snapshot.TotalUsers)

	// Count active users (had activity today)
	r.db.QueryRow(
		`SELECT COUNT(DISTINCT user_id) FROM audit_logs WHERE DATE(created_at) = ?`,
		snapshot.Date,
	).Scan(&snapshot.ActiveUsers)

	// Count words added today
	r.db.QueryRow(
		`SELECT COUNT(*) FROM words WHERE DATE(created_at) = ?`,
		snapshot.Date,
	).Scan(&snapshot.TotalWordsAdded)

	// Count reviews today
	r.db.QueryRow(
		`SELECT COUNT(*) FROM reviews WHERE DATE(last_review) = ?`,
		snapshot.Date,
	).Scan(&snapshot.TotalReviews)

	// Calculate average success rate
	var total, correct int
	r.db.QueryRow(
		`SELECT SUM(total_reviews), SUM(correct_reviews) FROM reviews WHERE DATE(last_review) = ?`,
		snapshot.Date,
	).Scan(&total, &correct)
	if total > 0 {
		snapshot.AvgSuccessRate = float64(correct) / float64(total) * 100
	}

	// Count quizzes today
	r.db.QueryRow(
		`SELECT COUNT(*) FROM quizzes WHERE DATE(created_at) = ?`,
		snapshot.Date,
	).Scan(&snapshot.TotalQuizzes)

	// Count AI requests today
	r.db.QueryRow(
		`SELECT COUNT(*) FROM ai_results WHERE DATE(created_at) = ?`,
		snapshot.Date,
	).Scan(&snapshot.TotalAIRequests)

	// Insert or update snapshot
	_, err := r.db.Exec(
		`INSERT INTO analytics_snapshots (date, total_users, active_users, total_words_added, total_reviews, avg_success_rate, total_quizzes, total_ai_requests)
		 VALUES (?, ?, ?, ?, ?, ?, ?, ?)
		 ON DUPLICATE KEY UPDATE
		 total_users=?, active_users=?, total_words_added=?, total_reviews=?, avg_success_rate=?, total_quizzes=?, total_ai_requests=?`,
		snapshot.Date, snapshot.TotalUsers, snapshot.ActiveUsers, snapshot.TotalWordsAdded,
		snapshot.TotalReviews, snapshot.AvgSuccessRate, snapshot.TotalQuizzes, snapshot.TotalAIRequests,
		snapshot.TotalUsers, snapshot.ActiveUsers, snapshot.TotalWordsAdded,
		snapshot.TotalReviews, snapshot.AvgSuccessRate, snapshot.TotalQuizzes, snapshot.TotalAIRequests,
	)
	return err
}

// GetAnalyticsTrend retrieves analytics for a date range.
func (r *Repository) GetAnalyticsTrend(startDate, endDate string) ([]models.AnalyticsSnapshot, error) {
	rows, err := r.db.Query(
		`SELECT id, date, total_users, active_users, total_words_added, total_reviews, avg_success_rate, total_quizzes, total_ai_requests, created_at
		 FROM analytics_snapshots
		 WHERE date BETWEEN ? AND ?
		 ORDER BY date ASC`,
		startDate, endDate,
	)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var snapshots []models.AnalyticsSnapshot
	for rows.Next() {
		var snapshot models.AnalyticsSnapshot
		if err := rows.Scan(&snapshot.ID, &snapshot.Date, &snapshot.TotalUsers, &snapshot.ActiveUsers,
			&snapshot.TotalWordsAdded, &snapshot.TotalReviews, &snapshot.AvgSuccessRate,
			&snapshot.TotalQuizzes, &snapshot.TotalAIRequests, &snapshot.CreatedAt); err != nil {
			return nil, err
		}
		snapshots = append(snapshots, snapshot)
	}
	return snapshots, rows.Err()
}

// GetUserStats retrieves aggregated learning statistics for a user.
func (r *Repository) GetUserStats(userID int64) (*models.UserStats, error) {
	stats := &models.UserStats{UserID: userID}

	r.db.QueryRow("SELECT COUNT(*) FROM words WHERE user_id=?", userID).Scan(&stats.TotalWords)
	r.db.QueryRow("SELECT COUNT(*) FROM words WHERE user_id=? AND learned=1", userID).Scan(&stats.LearnedWords)
	r.db.QueryRow(
		`SELECT COUNT(*) FROM reviews rv
		 JOIN words w ON w.id = rv.word_id
		 WHERE rv.user_id=? AND rv.next_review <= NOW() AND w.learned=0`,
		userID,
	).Scan(&stats.DueReviews)

	var total, correct int
	r.db.QueryRow(
		"SELECT COALESCE(SUM(total_reviews), 0), COALESCE(SUM(correct_reviews), 0) FROM reviews WHERE user_id=?",
		userID,
	).Scan(&total, &correct)
	if total > 0 {
		stats.AvgSuccessRate = float64(correct) / float64(total) * 100
	}

	r.db.QueryRow(
		"SELECT COUNT(*) FROM quizzes WHERE user_id=?",
		userID,
	).Scan(&stats.TotalQuizzes)

	return stats, nil
}
