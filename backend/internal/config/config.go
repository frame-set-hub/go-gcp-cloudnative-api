package config

import (
	"fmt"
	"os"
	"strconv"
	"strings"
	"time"

	"github.com/joho/godotenv"
)

type Config struct {
	Port             string
	DatabaseURL      string
	JWTSecret        string
	JWTExpiry        time.Duration
	GCPProjectID     string
	PubSubTopicID    string
	PubSubSubID      string
	DisablePubSub    bool
	CORSAllowOrigins []string
}

func Load() (*Config, error) {
	_ = godotenv.Load()

	jwtExp := getEnv("JWT_EXPIRY_HOURS", "24")
	hours, err := strconv.Atoi(jwtExp)
	if err != nil || hours <= 0 {
		hours = 24
	}

	dbURL := os.Getenv("DATABASE_URL")
	if dbURL == "" {
		dbURL = "postgres://app:app@localhost:5433/taskapp?sslmode=disable"
	}

	disablePS := os.Getenv("DISABLE_PUBSUB") == "true" || os.Getenv("DISABLE_PUBSUB") == "1"

	origins := os.Getenv("CORS_ORIGINS")
	if origins == "" {
		origins = "http://localhost:5173,http://127.0.0.1:5173"
	}
	var allow []string
	for _, o := range splitComma(origins) {
		if o != "" {
			allow = append(allow, o)
		}
	}

	c := &Config{
		Port:             getEnv("PORT", "8080"),
		DatabaseURL:      dbURL,
		JWTSecret:        os.Getenv("JWT_SECRET"),
		JWTExpiry:        time.Duration(hours) * time.Hour,
		GCPProjectID:     os.Getenv("GCP_PROJECT_ID"),
		PubSubTopicID:    getEnv("PUBSUB_TOPIC_ID", "task-events"),
		PubSubSubID:      getEnv("PUBSUB_SUBSCRIPTION_ID", "task-events-sub"),
		DisablePubSub:    disablePS,
		CORSAllowOrigins: allow,
	}
	if c.JWTSecret == "" {
		return nil, fmt.Errorf("JWT_SECRET is required")
	}
	return c, nil
}

func getEnv(key, def string) string {
	if v := os.Getenv(key); v != "" {
		return v
	}
	return def
}

func splitComma(s string) []string {
	var out []string
	for _, part := range strings.Split(s, ",") {
		p := strings.TrimSpace(part)
		if p != "" {
			out = append(out, p)
		}
	}
	return out
}
