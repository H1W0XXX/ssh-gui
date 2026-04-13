package tunnelx

import (
	"context"
	"fmt"
	"io"
	"net"
	"sort"
	"strings"
	"sync"

	"golang.org/x/crypto/ssh"

	"sshgui/internal/model"
	"sshgui/internal/sshcore"
)

type HostGetter interface {
	GetHost(id string) (model.Host, error)
}

type CreateRequest struct {
	Name       string
	HostID     string
	Direction  model.TunnelDirection
	ListenAddr string
	TargetAddr string
}

type Service struct {
	hosts HostGetter
	pool  *sshcore.Pool

	mu      sync.RWMutex
	tunnels map[string]*activeTunnel
}

type activeTunnel struct {
	info      model.Tunnel
	sshClient *ssh.Client
	listener  net.Listener

	mu        sync.RWMutex
	closed    bool
	closeOnce sync.Once
}

func NewService(hosts HostGetter, pool *sshcore.Pool) *Service {
	return &Service{
		hosts:   hosts,
		pool:    pool,
		tunnels: make(map[string]*activeTunnel),
	}
}

func (s *Service) List() []model.Tunnel {
	s.mu.RLock()
	defer s.mu.RUnlock()

	out := make([]model.Tunnel, 0, len(s.tunnels))
	for _, tunnel := range s.tunnels {
		out = append(out, tunnel.snapshot())
	}
	sort.Slice(out, func(i, j int) bool {
		if out[i].HostID == out[j].HostID {
			return out[i].Name < out[j].Name
		}
		return out[i].HostID < out[j].HostID
	})
	return out
}

func (s *Service) Create(_ context.Context, req CreateRequest) (model.Tunnel, error) {
	if req.HostID == "" {
		return model.Tunnel{}, fmt.Errorf("缺少主机")
	}
	if req.Direction != model.TunnelDirectionLocal && req.Direction != model.TunnelDirectionRemote {
		return model.Tunnel{}, fmt.Errorf("隧道方向无效")
	}

	listenAddr, err := normalizeTCPAddr(req.ListenAddr, "127.0.0.1")
	if err != nil {
		return model.Tunnel{}, fmt.Errorf("监听地址无效: %w", err)
	}
	targetAddr, err := normalizeTCPAddr(req.TargetAddr, "127.0.0.1")
	if err != nil {
		return model.Tunnel{}, fmt.Errorf("目标地址无效: %w", err)
	}

	host, err := s.hosts.GetHost(req.HostID)
	if err != nil {
		return model.Tunnel{}, err
	}
	client, err := s.pool.Get(host)
	if err != nil {
		return model.Tunnel{}, err
	}

	var listener net.Listener
	switch req.Direction {
	case model.TunnelDirectionLocal:
		listener, err = net.Listen("tcp", listenAddr)
	case model.TunnelDirectionRemote:
		listener, err = client.Listen("tcp", listenAddr)
	}
	if err != nil {
		return model.Tunnel{}, err
	}

	name := strings.TrimSpace(req.Name)
	if name == "" {
		if req.Direction == model.TunnelDirectionLocal {
			name = "本地 -> 远端"
		} else {
			name = "远端 -> 本地"
		}
	}

	info := model.Tunnel{
		ID:         newTunnelID(),
		Name:       name,
		HostID:     req.HostID,
		Direction:  req.Direction,
		ListenAddr: listenAddr,
		TargetAddr: targetAddr,
		Status:     "running",
		Warning:    buildTunnelWarning(req.Direction, listenAddr),
	}

	active := &activeTunnel{
		info:      info,
		sshClient: client,
		listener:  listener,
	}

	s.mu.Lock()
	s.tunnels[info.ID] = active
	s.mu.Unlock()

	go s.acceptLoop(info.ID, active)
	return info, nil
}

func (s *Service) Close(_ context.Context, id string) error {
	s.mu.Lock()
	tunnel, ok := s.tunnels[id]
	if ok {
		delete(s.tunnels, id)
	}
	s.mu.Unlock()
	if !ok {
		return fmt.Errorf("隧道 %s 不存在", id)
	}
	return tunnel.close()
}

func (s *Service) CloseAll() error {
	s.mu.Lock()
	tunnels := make([]*activeTunnel, 0, len(s.tunnels))
	for id, tunnel := range s.tunnels {
		tunnels = append(tunnels, tunnel)
		delete(s.tunnels, id)
	}
	s.mu.Unlock()

	var firstErr error
	for _, tunnel := range tunnels {
		if err := tunnel.close(); err != nil && firstErr == nil {
			firstErr = err
		}
	}
	return firstErr
}

func (s *Service) acceptLoop(id string, tunnel *activeTunnel) {
	for {
		conn, err := tunnel.listener.Accept()
		if err != nil {
			if tunnel.isClosed() {
				return
			}
			tunnel.setStatus("error", strings.TrimSpace(err.Error()))
			return
		}
		go s.handleConnection(tunnel, conn)
	}
}

func (s *Service) handleConnection(tunnel *activeTunnel, incoming net.Conn) {
	var upstream net.Conn
	var err error

	switch tunnel.snapshot().Direction {
	case model.TunnelDirectionLocal:
		upstream, err = tunnel.sshClient.Dial("tcp", tunnel.snapshot().TargetAddr)
	case model.TunnelDirectionRemote:
		upstream, err = net.Dial("tcp", tunnel.snapshot().TargetAddr)
	default:
		err = fmt.Errorf("unsupported direction")
	}
	if err != nil {
		_ = incoming.Close()
		return
	}

	relay(incoming, upstream)
}

func (t *activeTunnel) snapshot() model.Tunnel {
	t.mu.RLock()
	defer t.mu.RUnlock()
	return t.info
}

func (t *activeTunnel) setStatus(status string, warning string) {
	t.mu.Lock()
	defer t.mu.Unlock()
	t.info.Status = status
	if warning != "" {
		t.info.Warning = warning
	}
}

func (t *activeTunnel) isClosed() bool {
	t.mu.RLock()
	defer t.mu.RUnlock()
	return t.closed
}

func (t *activeTunnel) close() error {
	var closeErr error
	t.closeOnce.Do(func() {
		t.mu.Lock()
		t.closed = true
		t.info.Status = "closed"
		t.mu.Unlock()
		closeErr = t.listener.Close()
	})
	return closeErr
}

func normalizeTCPAddr(value string, defaultHost string) (string, error) {
	value = strings.TrimSpace(value)
	if value == "" {
		return "", fmt.Errorf("地址不能为空")
	}
	if _, _, err := net.SplitHostPort(value); err == nil {
		return value, nil
	}
	if strings.HasPrefix(value, ":") {
		return net.JoinHostPort(defaultHost, strings.TrimPrefix(value, ":")), nil
	}
	if strings.Count(value, ":") == 0 {
		return net.JoinHostPort(defaultHost, value), nil
	}
	return "", fmt.Errorf("请使用 host:port 或 port 格式")
}

func buildTunnelWarning(direction model.TunnelDirection, listenAddr string) string {
	if direction != model.TunnelDirectionRemote {
		return ""
	}
	host, _, err := net.SplitHostPort(listenAddr)
	if err != nil {
		return ""
	}
	host = strings.Trim(host, "[]")
	if host != "0.0.0.0" && host != "::" {
		return ""
	}
	return "远端监听 0.0.0.0 需要在 sshd_config 开启 GatewayPorts yes 或 clientspecified，并重启 sshd。"
}

func relay(left net.Conn, right net.Conn) {
	var wg sync.WaitGroup
	wg.Add(2)

	go func() {
		defer wg.Done()
		_, _ = io.Copy(left, right)
		closeWrite(left)
	}()
	go func() {
		defer wg.Done()
		_, _ = io.Copy(right, left)
		closeWrite(right)
	}()

	wg.Wait()
	_ = left.Close()
	_ = right.Close()
}

func closeWrite(conn net.Conn) {
	type closeWriter interface {
		CloseWrite() error
	}
	if cw, ok := conn.(closeWriter); ok {
		_ = cw.CloseWrite()
	}
}
