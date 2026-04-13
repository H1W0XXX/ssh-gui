package store

import "sshgui/internal/model"

type JobStore interface {
	List() ([]model.Job, error)
}

type MemoryJobStore struct{}

func NewMemoryJobStore() *MemoryJobStore {
	return &MemoryJobStore{}
}

func (s *MemoryJobStore) List() ([]model.Job, error) {
	return []model.Job{}, nil
}
