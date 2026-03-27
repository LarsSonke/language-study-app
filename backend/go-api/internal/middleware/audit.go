package middleware

import (
	"encoding/json"
	"net/http"
	"strings"
	"time"
)

// AuditMiddlewareFunc is a handler that logs audit events asynchronously.
// It must be initialized with a function that writes audit logs to the database.
func AuditMiddleware(logFn func(action, resourceType string, userID int64, resourceID *int64, ipAddr, userAgent string, statusCode int)) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		// Don't audit non-API calls or health checks
		if !strings.HasPrefix(r.URL.Path, "/api/") || r.URL.Path == "/api/health" {
			return
		}

		userID := GetUserID(r)
		ipAddr := getClientIP(r)
		userAgent := r.Header.Get("User-Agent")

		// Determine action from method and path
		action := determineAction(r.Method, r.URL.Path)
		resourceType := determineResourceType(r.URL.Path)

		// Extract resource ID if present
		var resourceID *int64
		// For now, we'll log without resource ID; can be enhanced per endpoint
		statusCode := http.StatusOK // Will be updated by response handler

		// Log asynchronously to not block the request
		go logFn(action, resourceType, userID, resourceID, ipAddr, userAgent, statusCode)
	})
}

// getClientIP extracts the client IP address from the request,
// considering X-Forwarded-For and X-Real-IP headers for proxy scenarios.
func getClientIP(r *http.Request) string {
	// Check X-Forwarded-For header (used by proxies)
	if xff := r.Header.Get("X-Forwarded-For"); xff != "" {
		ips := strings.Split(xff, ",")
		return strings.TrimSpace(ips[0])
	}

	// Check X-Real-IP header
	if xri := r.Header.Get("X-Real-IP"); xri != "" {
		return xri
	}

	// Fall back to RemoteAddr
	return strings.Split(r.RemoteAddr, ":")[0]
}

// determineAction maps HTTP method and path to an audit action.
func determineAction(method, path string) string {
	actions := map[string]map[string]string{
		"POST": {
			"/api/auth/login":    "login",
			"/api/auth/register": "register",
			"/api/words":         "create_word",
			"/api/reviews":       "review_word",
			"/api/quizzes":       "generate_quiz",
			"/api/analyze":       "analyze_text",
		},
		"PUT": {
			"/api/words": "update_word",
		},
		"DELETE": {
			"/api/words": "delete_word",
		},
		"GET": {
			"/api/dashboard": "view_dashboard",
			"/api/analytics": "view_analytics",
		},
	}

	if method == "GET" && strings.HasPrefix(path, "/api/words") {
		return "view_words"
	}

	if actionMap, ok := actions[method]; ok {
		for pathPattern, action := range actionMap {
			if strings.HasPrefix(path, pathPattern) {
				return action
			}
		}
	}

	return strings.ToLower(method)
}

// determineResourceType maps API path to resource type.
func determineResourceType(path string) string {
	if strings.Contains(path, "/words") {
		return "word"
	}
	if strings.Contains(path, "/reviews") {
		return "review"
	}
	if strings.Contains(path, "/quizzes") {
		return "quiz"
	}
	if strings.Contains(path, "/analyze") {
		return "ai_result"
	}
	if strings.Contains(path, "/auth") {
		return "user"
	}
	if strings.Contains(path, "/analytics") {
		return "analytics"
	}
	return "unknown"
}

// AuditLogPayload is a helper struct to marshal audit data for changes tracking.
type AuditLogPayload struct {
	Timestamp time.Time              `json:"timestamp"`
	Changes   map[string]interface{} `json:"changes,omitempty"`
}

// MarshalChanges converts a map to JSON for storage in audit logs.
func MarshalChanges(changes map[string]interface{}) *string {
	if len(changes) == 0 {
		return nil
	}
	payload := AuditLogPayload{
		Timestamp: time.Now().UTC(),
		Changes:   changes,
	}
	data, err := json.Marshal(payload)
	if err != nil {
		return nil
	}
	str := string(data)
	return &str
}
