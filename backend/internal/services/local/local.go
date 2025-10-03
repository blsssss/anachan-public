package local

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"strings"
	"time"

	"backend-v1/internal/config"
	"backend-v1/internal/dto"
)

// Service — клиент локальной модели (Ollama)
// Делает HTTP-запрос к локальному серверу Ollama (/api/generate)
// и возвращает сгенерированный текст.

type Service struct {
	host       string
	model      string
	httpClient *http.Client
}

func NewService(cfg config.Config) *Service {
	return &Service{
		host:       strings.TrimRight(cfg.OllamaHost, "/"),
		model:      cfg.OllamaModel,
		httpClient: &http.Client{Timeout: clampTimeout(cfg.OllamaTimeout, 5*time.Second, 2*time.Minute)},
	}
}

func (s *Service) Generate(ctx context.Context, req dto.LocalRequest) (dto.LocalResponse, error) {
	if len(req.Lines) == 0 && strings.TrimSpace(req.Prompt) == "" {
		return dto.LocalResponse{Output: ""}, nil
	}

	prompt := buildPrompt(req.Prompt, req.Lines)

	payload := struct {
		Model  string `json:"model"`
		Prompt string `json:"prompt"`
		Stream bool   `json:"stream"`
	}{
		Model:  s.model,
		Prompt: prompt,
		Stream: false,
	}
	body, err := json.Marshal(payload)
	if err != nil {
		return dto.LocalResponse{}, err
	}

	url := fmt.Sprintf("%s/api/generate", s.host)
	hreq, err := http.NewRequestWithContext(ctx, http.MethodPost, url, bytes.NewReader(body))
	if err != nil {
		return dto.LocalResponse{}, err
	}
	hreq.Header.Set("Content-Type", "application/json")

	resp, err := s.httpClient.Do(hreq)
	if err != nil {
		return dto.LocalResponse{}, err
	}
	defer resp.Body.Close()

	respBody, err := io.ReadAll(resp.Body)
	if err != nil {
		return dto.LocalResponse{}, err
	}
	if resp.StatusCode < 200 || resp.StatusCode >= 300 {
		return dto.LocalResponse{}, fmt.Errorf("ollama error: status %d, body: %s", resp.StatusCode, string(respBody))
	}

	var or ollamaResponse
	if err := json.Unmarshal(respBody, &or); err != nil {
		return dto.LocalResponse{}, err
	}
	text := strings.TrimSpace(or.Response)
	return dto.LocalResponse{Output: text}, nil
}

type ollamaResponse struct {
	Model    string `json:"model"`
	Created  int64  `json:"created"`
	Response string `json:"response"`
}

func buildPrompt(prompt string, lines []string) string {
	parts := make([]string, 0, 3)
	if s := strings.TrimSpace(prompt); s != "" {
		parts = append(parts, s)
	}
	if len(lines) > 0 {
		parts = append(parts, "\nLogs:\n"+strings.Join(lines, "\n"))
	}
	return strings.Join(parts, "\n\n")
}

func clampTimeout(v, min, max time.Duration) time.Duration {
	if v <= 0 {
		return min
	}
	if v < min {
		return min
	}
	if v > max {
		return max
	}
	return v
}
