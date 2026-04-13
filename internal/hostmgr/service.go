package hostmgr

import (
	"context"

	"sshgui/internal/model"
	"sshgui/internal/store"
)

type Connector interface {
	TestConnection(context.Context, model.Host) error
	ProbeCapabilities(context.Context, model.Host) (model.HostCapability, error)
}

type Service struct {
	store     store.HostStore
	connector Connector
}

func NewService(hostStore store.HostStore, connector Connector) *Service {
	return &Service{
		store:     hostStore,
		connector: connector,
	}
}

func (s *Service) ListHosts() ([]model.HostSummary, error) {
	hosts, err := s.store.List()
	if err != nil {
		return nil, err
	}

	out := make([]model.HostSummary, 0, len(hosts))
	for _, host := range hosts {
		out = append(out, model.HostSummary{
			ID:     host.ID,
			Name:   host.Name,
			Remark: host.Remark,
			Host:   host.Host,
			Port:   host.Port,
			User:   host.User,
		})
	}
	return out, nil
}

func (s *Service) GetHost(id string) (model.Host, error) {
	return s.store.Get(id)
}

func (s *Service) TestConnection(ctx context.Context, id string) error {
	host, err := s.store.Get(id)
	if err != nil {
		return err
	}
	return s.connector.TestConnection(ctx, host)
}

func (s *Service) Capabilities(ctx context.Context, id string) (model.HostCapability, error) {
	host, err := s.store.Get(id)
	if err != nil {
		return model.HostCapability{}, err
	}
	return s.connector.ProbeCapabilities(ctx, host)
}
