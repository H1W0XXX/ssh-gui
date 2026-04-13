package dockerx

import (
	"context"
	"strings"

	"sshgui/internal/execx"
	"sshgui/internal/model"
)

type HostGetter interface {
	GetHost(id string) (model.Host, error)
}

type Service struct {
	hosts  HostGetter
	runner *execx.Runner
}

func NewService(hosts HostGetter, runner *execx.Runner) *Service {
	return &Service{
		hosts:  hosts,
		runner: runner,
	}
}

func (s *Service) ListImages(ctx context.Context, hostID string) ([]model.DockerImage, error) {
	host, err := s.hosts.GetHost(hostID)
	if err != nil {
		return nil, err
	}
	cmd := `docker images --format "{{.Repository}}\t{{.Tag}}\t{{.ID}}\t{{.CreatedSince}}\t{{.Size}}"`
	res, err := s.runner.Run(ctx, host, cmd)
	if err != nil {
		return nil, err
	}
	return parseImages(res.Stdout), nil
}

func (s *Service) ListContainers(ctx context.Context, hostID string) ([]model.Container, error) {
	host, err := s.hosts.GetHost(hostID)
	if err != nil {
		return nil, err
	}
	cmd := `docker ps -a --format "{{.ID}}\t{{.Image}}\t{{.Names}}\t{{.Status}}\t{{.Ports}}"`
	res, err := s.runner.Run(ctx, host, cmd)
	if err != nil {
		return nil, err
	}
	return parseContainers(res.Stdout), nil
}

func parseImages(output string) []model.DockerImage {
	lines := strings.Split(output, "\n")
	images := make([]model.DockerImage, 0, len(lines))
	for _, line := range lines {
		line = strings.TrimSpace(line)
		if line == "" {
			continue
		}
		parts := strings.Split(line, "\t")
		if len(parts) < 5 {
			continue
		}
		images = append(images, model.DockerImage{
			Repository: parts[0],
			Tag:        parts[1],
			ImageID:    parts[2],
			Created:    parts[3],
			Size:       parts[4],
		})
	}
	return images
}

func parseContainers(output string) []model.Container {
	lines := strings.Split(output, "\n")
	containers := make([]model.Container, 0, len(lines))
	for _, line := range lines {
		line = strings.TrimSpace(line)
		if line == "" {
			continue
		}
		parts := strings.Split(line, "\t")
		if len(parts) < 4 {
			continue
		}
		names := []string{}
		for _, item := range strings.Split(parts[2], ",") {
			item = strings.TrimSpace(item)
			if item != "" {
				names = append(names, item)
			}
		}
		ports := ""
		if len(parts) >= 5 {
			ports = parts[4]
		}
		containers = append(containers, model.Container{
			ContainerID: parts[0],
			Image:       parts[1],
			Names:       names,
			Status:      parts[3],
			Ports:       ports,
		})
	}
	return containers
}
