package dto

// LocalRequest сформирован DividePromptService для локальной модели
// Содержит исходные строки и готовый prompt (если нужен)
type LocalRequest struct {
	Lines  []string `json:"lines"`
	Prompt string   `json:"prompt"`
}

// RemoteRequest сформирован DividePromptService для удалённой модели
type RemoteRequest struct {
	Lines  []string `json:"lines"`
	Prompt string   `json:"prompt"`
}

// LocalResponse — ответ от локальной модели
type LocalResponse struct {
	Output string `json:"output"`
}

// RemoteResponse — ответ от удалённой модели
type RemoteResponse struct {
	Output string `json:"output"`
}

// MergedResponse — финальный ответ контроллера
// Поля названы согласно требованиям: localResponse и remoteResponse
type MergedResponse struct {
	LocalResponse  LocalResponse  `json:"localResponse"`
	RemoteResponse RemoteResponse `json:"remoteResponse"`
}

// ErrorResponse — унифицированная ошибка контроллера
type ErrorResponse struct {
	Error string `json:"error"`
}
