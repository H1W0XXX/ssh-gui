package store

import (
	"fmt"
	"os"
	"strings"

	"gopkg.in/yaml.v3"

	"sshgui/internal/model"
)

type HostStore interface {
	List() ([]model.Host, error)
	Get(id string) (model.Host, error)
}

type FileHostStore struct {
	path string
}

func NewFileHostStore(path string) *FileHostStore {
	return &FileHostStore{path: path}
}

func (s *FileHostStore) List() ([]model.Host, error) {
	data, err := os.ReadFile(s.path)
	if err != nil {
		return nil, fmt.Errorf("read hosts file %s: %w", s.path, err)
	}

	var root yaml.Node
	if err := yaml.Unmarshal(data, &root); err != nil {
		return nil, fmt.Errorf("unmarshal hosts file %s: %w", s.path, err)
	}

	if len(root.Content) == 0 || root.Content[0].Kind != yaml.SequenceNode {
		return nil, fmt.Errorf("hosts file %s must be a yaml list", s.path)
	}

	hosts := make([]model.Host, 0, len(root.Content[0].Content))
	for _, node := range root.Content[0].Content {
		host, err := decodeHostNode(node)
		if err != nil {
			return nil, fmt.Errorf("decode host config: %w", err)
		}
		hosts = append(hosts, host)
	}

	return hosts, nil
}

func (s *FileHostStore) Get(id string) (model.Host, error) {
	hosts, err := s.List()
	if err != nil {
		return model.Host{}, err
	}
	for _, host := range hosts {
		if host.ID == id {
			return host, nil
		}
	}
	return model.Host{}, fmt.Errorf("host %s not found", id)
}

type legacyHost struct {
	ID       string `yaml:"id"`
	Name     string `yaml:"name"`
	Remark   string `yaml:"remark"`
	Host     string `yaml:"host"`
	Port     int    `yaml:"port"`
	LanHost  string `yaml:"lanHost"`
	LanPort  int    `yaml:"lanPort"`
	User     string `yaml:"user"`
	Auth     string `yaml:"auth"`
	KeyPath  string `yaml:"keyPath"`
	Password string `yaml:"password"`
}

func decodeHostNode(node *yaml.Node) (model.Host, error) {
	var host model.Host
	_ = node.Decode(&host)

	var legacy legacyHost
	_ = node.Decode(&legacy)

	if host.ID == "" {
		host.ID = legacy.ID
	}
	if host.Name == "" {
		host.Name = legacy.Name
	}
	if host.Remark == "" {
		host.Remark = legacy.Remark
	}
	if host.Host == "" {
		host.Host = legacy.Host
	}
	if host.Port == 0 {
		host.Port = legacy.Port
	}
	if host.LanHost == "" {
		host.LanHost = legacy.LanHost
	}
	if host.LanPort == 0 {
		host.LanPort = legacy.LanPort
	}
	if host.User == "" {
		host.User = legacy.User
	}

	if host.Auth.Type == "" && legacy.Auth != "" {
		host.Auth.Type = model.AuthType(legacy.Auth)
		host.Auth.KeyPath = legacy.KeyPath
		host.Auth.Password = legacy.Password
	}

	if host.ID == "" {
		host.ID = strings.TrimSpace(host.Name)
		if host.ID == "" {
			host.ID = slugifyHostID(host.Host)
		}
	}
	if host.Port == 0 {
		host.Port = 22
	}
	if host.HostKey.Mode == "" {
		host.HostKey.Mode = model.HostKeyModeInsecure
	}
	return host, nil
}

func slugifyHostID(name string) string {
	value := strings.TrimSpace(name)
	if value == "" {
		return "host"
	}
	return value
}
