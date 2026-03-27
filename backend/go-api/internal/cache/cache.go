package cache

import (
	"context"
	"encoding/json"
	"fmt"
	"os"
	"time"

	"github.com/redis/go-redis/v9"
)

// Client wraps the Redis client.
type Client struct {
	rdb *redis.Client
}

// NewRedisClient initializes a Redis connection from environment variables.
func NewRedisClient() (*Client, error) {
	host := os.Getenv("REDIS_HOST")
	port := os.Getenv("REDIS_PORT")
	if host == "" {
		host = "localhost"
	}
	if port == "" {
		port = "6379"
	}

	rdb := redis.NewClient(&redis.Options{
		Addr:     fmt.Sprintf("%s:%s", host, port),
		Password: os.Getenv("REDIS_PASSWORD"),
		DB:       0,
	})

	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	if err := rdb.Ping(ctx).Err(); err != nil {
		return nil, fmt.Errorf("failed to connect to Redis: %w", err)
	}

	return &Client{rdb: rdb}, nil
}

// Set stores a value with optional expiration.
func (c *Client) Set(ctx context.Context, key string, value interface{}, expiration time.Duration) error {
	data, err := json.Marshal(value)
	if err != nil {
		return err
	}
	return c.rdb.Set(ctx, key, string(data), expiration).Err()
}

// Get retrieves and unmarshals a value.
func (c *Client) Get(ctx context.Context, key string, dest interface{}) error {
	val, err := c.rdb.Get(ctx, key).Result()
	if err != nil {
		return err
	}
	return json.Unmarshal([]byte(val), dest)
}

// Delete removes a key.
func (c *Client) Delete(ctx context.Context, keys ...string) error {
	return c.rdb.Del(ctx, keys...).Err()
}

// SetString stores a raw string value.
func (c *Client) SetString(ctx context.Context, key string, value string, expiration time.Duration) error {
	return c.rdb.Set(ctx, key, value, expiration).Err()
}

// GetString retrieves a raw string value.
func (c *Client) GetString(ctx context.Context, key string) (string, error) {
	return c.rdb.Get(ctx, key).Result()
}

// Exists checks if a key exists.
func (c *Client) Exists(ctx context.Context, key string) bool {
	return c.rdb.Exists(ctx, key).Val() > 0
}

// Close closes the Redis connection.
func (c *Client) Close() error {
	return c.rdb.Close()
}

// CacheKeys defines standardized cache key patterns
const (
	UserStatsKey   = "user:%d:stats"
	DashboardKey   = "user:%d:dashboard"
	AnalyticsKey   = "analytics:%s:%s" // startDate:endDate
	AuditLogsKey   = "audit:%d"
	QuizOptionsKey = "quiz:%d:options"
	AIResultKey    = "ai:%s:%s" // mode:text
)

// GetUserStatsKey generates a cache key for user stats.
func GetUserStatsKey(userID int64) string {
	return fmt.Sprintf(UserStatsKey, userID)
}

// GetDashboardKey generates a cache key for user dashboard.
func GetDashboardKey(userID int64) string {
	return fmt.Sprintf(DashboardKey, userID)
}

// GetAnalyticsKey generates a cache key for analytics trend.
func GetAnalyticsKey(startDate, endDate string) string {
	return fmt.Sprintf(AnalyticsKey, startDate, endDate)
}

// GetAuditLogsKey generates a cache key for audit logs.
func GetAuditLogsKey(userID int64) string {
	return fmt.Sprintf(AuditLogsKey, userID)
}

// GetQuizOptionsKey generates a cache key for quiz options.
func GetQuizOptionsKey(wordID int64) string {
	return fmt.Sprintf(QuizOptionsKey, wordID)
}

// GetAIResultKey generates a cache key for AI results.
func GetAIResultKey(mode, text string) string {
	return fmt.Sprintf(AIResultKey, mode, text)
}
