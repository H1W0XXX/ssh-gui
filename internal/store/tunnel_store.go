package store

import "sshgui/internal/model"

type TunnelStore interface {
	List() ([]model.Tunnel, error)
}

type MemoryTunnelStore struct{}

func NewMemoryTunnelStore() *MemoryTunnelStore {
	return &MemoryTunnelStore{}
}

func (s *MemoryTunnelStore) List() ([]model.Tunnel, error) {
	return []model.Tunnel{}, nil
}
