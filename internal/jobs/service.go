package jobs

import "sshgui/internal/model"

type Service struct{}

func NewService() *Service {
	return &Service{}
}

func (s *Service) List() []model.Job {
	return []model.Job{}
}
