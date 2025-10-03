package merge

import "backend-v1/internal/dto"

// Service склеивает ответы локальной и удалённой моделей

type Service struct{}

func NewService() *Service { return &Service{} }

func (s *Service) Merge(local dto.LocalResponse, remote dto.RemoteResponse) dto.MergedResponse {
	return dto.MergedResponse{
		LocalResponse:  local,
		RemoteResponse: remote,
	}
}
