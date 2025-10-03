package remote

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net"
	"net/http"
	"net/url"
	"os"
	"strings"
	"time"

	"backend-v1/internal/config"
	"backend-v1/internal/dto"
)

// Service — заглушка удалённой модели (например, Gemini)
// На практике здесь будет HTTP-запрос в облако через httpclient
//TODO Доделать доконца сервис, который отправляет реквест нейронке гемини
//TODO Он еще должен вначале каждой сессии отправлять начальный реквест с character

type Service struct {
	apiKey     string
	model      string
	endpoint   string
	system     string
	httpClient *http.Client
}

func NewService(cfg config.Config) *Service {
	// Merge system instruction from file (if provided) and env string
	sys := cfg.GeminiSystem
	if p := strings.TrimSpace(cfg.GeminiSystemFile); p != "" {
		if b, err := os.ReadFile(p); err == nil {
			fileText := string(b)
			if strings.TrimSpace(sys) != "" {
				sys = fileText + "\n\n" + sys
			} else {
				sys = fileText
			}
		}
	}
	return &Service{
		apiKey:     cfg.GeminiAPIKey,
		model:      cfg.GeminiModel,
		endpoint:   cfg.GeminiEndpoint,
		system:     sys,
		httpClient: &http.Client{Timeout: cfg.GeminiTimeout},
	}
}

func (s *Service) Generate(ctx context.Context, req dto.RemoteRequest) (dto.RemoteResponse, error) {
	if len(req.Lines) == 0 {
		return dto.RemoteResponse{Output: ""}, nil
	}

	// If API key is not set, return a mock note to avoid breaking local dev
	if strings.TrimSpace(s.apiKey) == "" {
		out := "[Gemini disabled: set GEMINI_API_KEY to enable real remote analysis]\n" + strings.Join(req.Lines, "\n")
		return dto.RemoteResponse{Output: out}, nil
	}

	userText := buildUserPrompt(req.Prompt, req.Lines)
	payload := buildGeminiPayload(s.system, userText)
	body, err := json.Marshal(payload)
	if err != nil {
		return dto.RemoteResponse{}, err
	}

	endpoint := strings.TrimRight(s.endpoint, "/")
	u := fmt.Sprintf("%s/models/%s:generateContent?key=%s", endpoint, url.PathEscape(s.model), url.QueryEscape(s.apiKey))

	httpReq, err := http.NewRequestWithContext(ctx, http.MethodPost, u, bytes.NewReader(body))
	if err != nil {
		return dto.RemoteResponse{}, err
	}
	httpReq.Header.Set("Content-Type", "application/json")

	// Minimal retry for transient issues (timeouts, 429, 5xx)
	maxAttempts := 3
	var lastErr error
	for attempt := 1; attempt <= maxAttempts; attempt++ {
		resp, err := s.httpClient.Do(httpReq)
		if err != nil {
			// Respect context cancellation/deadline
			if ctx.Err() != nil {
				return dto.RemoteResponse{}, fmt.Errorf("gemini request canceled: %w", ctx.Err())
			}
			// Retry on timeouts
			if ne, ok := err.(net.Error); ok && ne.Timeout() {
				lastErr = fmt.Errorf("timeout awaiting Gemini response: %w", err)
				if attempt < maxAttempts {
					backoff := time.Duration(1<<uint(attempt-1)) * time.Second
					select {
					case <-time.After(backoff):
						continue
					case <-ctx.Done():
						return dto.RemoteResponse{}, fmt.Errorf("gemini request canceled during backoff: %w", ctx.Err())
					}
				}
				return dto.RemoteResponse{}, lastErr
			}
			// Non-timeout error: no retry
			return dto.RemoteResponse{}, err
		}

		respBody, readErr := io.ReadAll(resp.Body)
		resp.Body.Close()
		if readErr != nil {
			lastErr = readErr
			if attempt < maxAttempts {
				backoff := time.Duration(1<<uint(attempt-1)) * time.Second
				select {
				case <-time.After(backoff):
					continue
				case <-ctx.Done():
					return dto.RemoteResponse{}, fmt.Errorf("gemini request canceled during backoff: %w", ctx.Err())
				}
			}
			return dto.RemoteResponse{}, readErr
		}

		if resp.StatusCode >= 200 && resp.StatusCode < 300 {
			var gr geminiResponse
			if err := json.Unmarshal(respBody, &gr); err != nil {
				return dto.RemoteResponse{}, err
			}
			text := gr.Text()
			if strings.TrimSpace(text) == "" {
				return dto.RemoteResponse{}, errors.New("gemini returned empty response")
			}
			return dto.RemoteResponse{Output: text}, nil
		}

		// Retry on 429/5xx
		if (resp.StatusCode == http.StatusTooManyRequests || resp.StatusCode >= 500) && attempt < maxAttempts {
			lastErr = fmt.Errorf("gemini error: status %d, body: %s", resp.StatusCode, string(respBody))
			backoff := time.Duration(1<<uint(attempt-1)) * time.Second
			select {
			case <-time.After(backoff):
				continue
			case <-ctx.Done():
				return dto.RemoteResponse{}, fmt.Errorf("gemini request canceled during backoff: %w", ctx.Err())
			}
		}

		// Non-retryable status or attempts exhausted
		return dto.RemoteResponse{}, fmt.Errorf("gemini error: status %d, body: %s", resp.StatusCode, string(respBody))
	}

	if lastErr != nil {
		return dto.RemoteResponse{}, lastErr
	}
	return dto.RemoteResponse{}, errors.New("unexpected state: request loop exited without result")
}

func buildUserPrompt(prompt string, lines []string) string {
	parts := make([]string, 0, 3)
	if s := strings.TrimSpace(prompt); s != "" {
		parts = append(parts, s)
	}
	if len(lines) > 0 {
		parts = append(parts, "\nLogs:\n"+strings.Join(lines, "\n"))
	}
	return strings.Join(parts, "\n\n")
}

type geminiPayload struct {
	SystemInstruction *geminiContent `json:"systemInstruction,omitempty"`
	Contents          []geminiMsg    `json:"contents"`
}

type geminiMsg struct {
	Role  string       `json:"role,omitempty"`
	Parts []geminiPart `json:"parts"`
}

type geminiContent struct {
	Parts []geminiPart `json:"parts"`
}

type geminiPart struct {
	Text string `json:"text,omitempty"`
}

func buildGeminiPayload(system, user string) geminiPayload {
	var sys *geminiContent
	if strings.TrimSpace(system) != "" {
		sys = &geminiContent{Parts: []geminiPart{{Text: system}}}
	}
	return geminiPayload{
		SystemInstruction: sys,
		Contents: []geminiMsg{
			{Role: "user", Parts: []geminiPart{{Text: user}}},
		},
	}
}

type geminiResponse struct {
	Candidates []struct {
		Content struct {
			Parts []struct {
				Text string `json:"text"`
			} `json:"parts"`
		} `json:"content"`
		FinishReason string `json:"finishReason"`
	} `json:"candidates"`
}

func (r geminiResponse) Text() string {
	if len(r.Candidates) == 0 {
		return ""
	}
	c := r.Candidates[0]
	var b strings.Builder
	for _, p := range c.Content.Parts {
		if p.Text != "" {
			b.WriteString(p.Text)
		}
	}
	return b.String()
}
