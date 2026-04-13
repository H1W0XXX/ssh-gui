package sshcore

import (
	"fmt"
	"sync"

	"golang.org/x/crypto/ssh"

	"sshgui/internal/model"
)

type Pool struct {
	mu      sync.Mutex
	clients map[string]*ssh.Client
}

func NewPool() *Pool {
	return &Pool{clients: make(map[string]*ssh.Client)}
}

func (p *Pool) Get(host model.Host) (*ssh.Client, error) {
	key := host.ID

	p.mu.Lock()
	if client, ok := p.clients[key]; ok {
		p.mu.Unlock()
		if isClientHealthy(client) {
			return client, nil
		}
		p.Evict(key)
	} else {
		p.mu.Unlock()
	}

	client, err := Dial(host)
	if err != nil {
		return nil, fmt.Errorf("dial ssh host %s: %w", host.ID, err)
	}

	p.mu.Lock()
	p.clients[key] = client
	p.mu.Unlock()
	return client, nil
}

func (p *Pool) Evict(key string) {
	p.mu.Lock()
	client, ok := p.clients[key]
	if ok {
		delete(p.clients, key)
	}
	p.mu.Unlock()
	if ok {
		_ = client.Close()
	}
}

func isClientHealthy(client *ssh.Client) bool {
	if client == nil {
		return false
	}
	session, err := client.NewSession()
	if err != nil {
		return false
	}
	_ = session.Close()
	return true
}

func (p *Pool) Close() error {
	p.mu.Lock()
	defer p.mu.Unlock()

	for key, client := range p.clients {
		_ = client.Close()
		delete(p.clients, key)
	}
	return nil
}
