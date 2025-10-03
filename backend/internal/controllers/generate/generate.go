package generate

import (
	"encoding/json"
	"errors"
	"io"
	"net/http"

	"backend-v1/internal/dto"
	"backend-v1/internal/logger"
	"backend-v1/internal/services/divide"
	"backend-v1/internal/services/local"
	"backend-v1/internal/services/merge"
	"backend-v1/internal/services/remote"
)

// Handler реализует http.Handler для POST /generate
// Ожидает multipart/form-data с полем "file" (логи)

type Handler struct {
	divide *divide.Service
	local  *local.Service
	remote *remote.Service
	merge  *merge.Service
	log    *logger.Logger
	maxMB  int64
}

// New создает хендлер. maxBodyBytes можно передать из конфигурации; если <=0, используется дефолт 25MB.
func New(divideSvc *divide.Service, localSvc *local.Service, remoteSvc *remote.Service, mergeSvc *merge.Service, log *logger.Logger, maxBodyBytes int64) http.Handler {
	if maxBodyBytes <= 0 {
		maxBodyBytes = 25 << 20
	}
	return &Handler{divide: divideSvc, local: localSvc, remote: remoteSvc, merge: mergeSvc, log: log, maxMB: maxBodyBytes}
}

func (h *Handler) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		h.writeError(w, http.StatusMethodNotAllowed, "method not allowed")
		return
	}

	// Ограничить размер тела
	r.Body = http.MaxBytesReader(w, r.Body, h.maxMB)

	// Для multipart
	if err := r.ParseMultipartForm(h.maxMB); err != nil {
		h.writeError(w, http.StatusBadRequest, "invalid multipart form: "+err.Error())
		return
	}

	file, _, err := r.FormFile("file")
	if err != nil {
		h.writeError(w, http.StatusBadRequest, "file field is required: "+err.Error())
		return
	}
	defer file.Close()

	// Резервная защита: wrap reader лимитом
	limited := io.LimitReader(file, h.maxMB)

	localReq, remoteReq, err := h.divide.Divide(limited)
	if err != nil {
		h.writeError(w, http.StatusBadRequest, "failed to read logs: "+err.Error())
		return
	}

	// Параллелить можно, но для простоты — последовательно
	ctx := r.Context()

	localResp, err := h.local.Generate(ctx, localReq)
	if err != nil {
		h.writeError(w, http.StatusBadGateway, "local model failed: "+err.Error())
		return
	}

	remoteResp, err := h.remote.Generate(ctx, remoteReq)
	if err != nil {
		h.writeError(w, http.StatusBadGateway, "remote model failed: "+err.Error())
		return
	}

	merged := h.merge.Merge(localResp, remoteResp)
	h.writeJSON(w, http.StatusOK, merged)
}

func (h *Handler) writeJSON(w http.ResponseWriter, status int, v any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(v)
}

func (h *Handler) writeError(w http.ResponseWriter, status int, msg string) {
	h.log.Error("request failed", "status", status, "error", msg)
	h.writeJSON(w, status, dto.ErrorResponse{Error: msg})
}

// For tests: to avoid unused import of errors if refactoring occurs
var _ = errors.New
