package config

import (
	"os"
	"strconv"
	"time"
)

type Config struct {
	Port              string
	ReadTimeout       time.Duration
	ReadHeaderTimeout time.Duration
	WriteTimeout      time.Duration
	IdleTimeout       time.Duration
	MaxBodyBytes      int64

	// Gemini settings
	GeminiAPIKey     string
	GeminiModel      string
	GeminiEndpoint   string
	GeminiSystem     string
	GeminiSystemFile string
	GeminiTimeout    time.Duration

	// Ollama (local) settings.
	OllamaHost    string
	OllamaModel   string
	OllamaTimeout time.Duration
}

func Load() Config {
	port := getenv("PORT", "8080")
	return Config{
		Port:              port,
		ReadTimeout:       durationEnv("READ_TIMEOUT", 120*time.Second),
		ReadHeaderTimeout: durationEnv("READ_HEADER_TIMEOUT", 30*time.Second),
		WriteTimeout:      durationEnv("WRITE_TIMEOUT", 180*time.Second),
		IdleTimeout:       durationEnv("IDLE_TIMEOUT", 180*time.Second),
		MaxBodyBytes:      int64Env("MAX_BODY_BYTES", 25<<20), // 25MB

		GeminiAPIKey:     getenv("GEMINI_API_KEY", "INSERT_API_KEY_HERE"),
		GeminiModel:      getenv("GEMINI_MODEL", "gemini-2.5-pro"),
		GeminiEndpoint:   getenv("GEMINI_ENDPOINT", "https://generativelanguage.googleapis.com/v1beta"),
		GeminiSystem:     getenv("GEMINI_SYSTEM", ""),
		GeminiSystemFile: getenv("GEMINI_SYSTEM_FILE", ""),
		GeminiTimeout:    durationEnv("GEMINI_TIMEOUT", 120*time.Second),

		OllamaHost:    getenv("OLLAMA_HOST", "http://localhost:11434"),
		OllamaModel:   getenv("OLLAMA_MODEL", "INSERT_MODEL_HERE"),
		OllamaTimeout: durationEnv("OLLAMA_TIMEOUT", 180*time.Second),
	}
}

func getenv(key, def string) string {
	if v := os.Getenv(key); v != "" {
		return v
	}
	return def
}

func durationEnv(key string, def time.Duration) time.Duration {
	if v := os.Getenv(key); v != "" {
		if d, err := time.ParseDuration(v); err == nil {
			return d
		}
	}
	return def
}

func int64Env(key string, def int64) int64 {
	if v := os.Getenv(key); v != "" {
		if n, err := strconv.ParseInt(v, 10, 64); err == nil {
			return n
		}
	}
	return def
}
