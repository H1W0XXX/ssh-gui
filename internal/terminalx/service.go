package terminalx

import (
	"bytes"
	"context"
	"fmt"
	"io"
	"sync"
	"time"

	"golang.org/x/crypto/ssh"

	"sshgui/internal/model"
	"sshgui/internal/sshcore"
)

type HostGetter interface {
	GetHost(id string) (model.Host, error)
}

type Event struct {
	Type string `json:"type"`
	Data string `json:"data"`
}

type Service struct {
	hosts    HostGetter
	mu       sync.RWMutex
	sessions map[string]*sessionState
}

type sessionState struct {
	info        model.TerminalSession
	client      *ssh.Client
	session     *ssh.Session
	stdin       io.WriteCloser
	backlog     bytes.Buffer
	backlogMu   sync.Mutex
	subscribers map[chan Event]struct{}
	subsMu      sync.RWMutex
	closed      bool
	closeMu     sync.Mutex
}

func NewService(hosts HostGetter) *Service {
	return &Service{
		hosts:    hosts,
		sessions: make(map[string]*sessionState),
	}
}

func (s *Service) Create(ctx context.Context, hostID string, cols, rows int, command string, title string) (model.TerminalSession, error) {
	host, err := s.hosts.GetHost(hostID)
	if err != nil {
		return model.TerminalSession{}, err
	}

	if cols <= 0 {
		cols = 120
	}
	if rows <= 0 {
		rows = 32
	}

	client, err := sshcore.Dial(host)
	if err != nil {
		return model.TerminalSession{}, err
	}

	session, err := client.NewSession()
	if err != nil {
		_ = client.Close()
		return model.TerminalSession{}, fmt.Errorf("new terminal session: %w", err)
	}

	stdin, err := session.StdinPipe()
	if err != nil {
		_ = session.Close()
		_ = client.Close()
		return model.TerminalSession{}, fmt.Errorf("terminal stdin pipe: %w", err)
	}

	stdout, err := session.StdoutPipe()
	if err != nil {
		_ = session.Close()
		_ = client.Close()
		return model.TerminalSession{}, fmt.Errorf("terminal stdout pipe: %w", err)
	}

	stderr, err := session.StderrPipe()
	if err != nil {
		_ = session.Close()
		_ = client.Close()
		return model.TerminalSession{}, fmt.Errorf("terminal stderr pipe: %w", err)
	}

	if err := session.RequestPty("xterm-256color", rows, cols, ssh.TerminalModes{
		ssh.ECHO:          1,
		ssh.TTY_OP_ISPEED: 14400,
		ssh.TTY_OP_OSPEED: 14400,
	}); err != nil {
		_ = session.Close()
		_ = client.Close()
		return model.TerminalSession{}, fmt.Errorf("request pty: %w", err)
	}

	if err := session.Shell(); err != nil {
		_ = session.Close()
		_ = client.Close()
		return model.TerminalSession{}, fmt.Errorf("start shell: %w", err)
	}

	info := model.TerminalSession{
		ID:        newSessionID(),
		HostID:    host.ID,
		HostName:  host.Name,
		Title:     host.Name,
		Status:    "running",
		Cols:      cols,
		Rows:      rows,
		CreatedAt: time.Now(),
	}
	if title != "" {
		info.Title = title
	}
	state := &sessionState{
		info:        info,
		client:      client,
		session:     session,
		stdin:       stdin,
		subscribers: make(map[chan Event]struct{}),
	}

	s.mu.Lock()
	s.sessions[info.ID] = state
	s.mu.Unlock()

	if command != "" {
		_, _ = io.WriteString(stdin, command+"\n")
	}

	go s.readLoop(state, stdout)
	go s.readLoop(state, stderr)
	go s.waitLoop(state)
	return info, nil
}

func (s *Service) List() []model.TerminalSession {
	s.mu.RLock()
	defer s.mu.RUnlock()

	out := make([]model.TerminalSession, 0, len(s.sessions))
	for _, state := range s.sessions {
		if state.closed || state.info.Status == "closed" {
			continue
		}
		out = append(out, state.info)
	}
	return out
}

func (s *Service) SendInput(_ context.Context, id string, data string) error {
	state, err := s.get(id)
	if err != nil {
		return err
	}
	_, err = io.WriteString(state.stdin, data)
	return err
}

func (s *Service) Resize(_ context.Context, id string, cols, rows int) error {
	state, err := s.get(id)
	if err != nil {
		return err
	}
	if cols <= 0 || rows <= 0 {
		return fmt.Errorf("invalid terminal size")
	}
	if err := state.session.WindowChange(rows, cols); err != nil {
		return err
	}
	state.info.Cols = cols
	state.info.Rows = rows
	return nil
}

func (s *Service) Close(_ context.Context, id string) error {
	state, err := s.get(id)
	if err != nil {
		return err
	}
	return s.closeState(state)
}

func (s *Service) Subscribe(id string) (<-chan Event, string, func(), error) {
	state, err := s.get(id)
	if err != nil {
		return nil, "", nil, err
	}

	ch := make(chan Event, 32)
	state.subsMu.Lock()
	state.subscribers[ch] = struct{}{}
	state.subsMu.Unlock()

	snapshot := state.snapshot()
	cancel := func() {
		state.subsMu.Lock()
		if _, ok := state.subscribers[ch]; ok {
			delete(state.subscribers, ch)
			close(ch)
		}
		state.subsMu.Unlock()
	}
	return ch, snapshot, cancel, nil
}

func (s *Service) get(id string) (*sessionState, error) {
	s.mu.RLock()
	defer s.mu.RUnlock()

	state, ok := s.sessions[id]
	if !ok {
		return nil, fmt.Errorf("terminal session %s not found", id)
	}
	return state, nil
}

func (s *Service) readLoop(state *sessionState, reader io.Reader) {
	buf := make([]byte, 4096)
	for {
		n, err := reader.Read(buf)
		if n > 0 {
			state.appendOutput(string(buf[:n]))
		}
		if err != nil {
			if err != io.EOF {
				state.appendOutput("\r\n[terminal error] " + err.Error() + "\r\n")
			}
			return
		}
	}
}

func (s *Service) waitLoop(state *sessionState) {
	_ = state.session.Wait()
	_ = s.closeState(state)
}

func (s *Service) closeState(state *sessionState) error {
	state.closeMu.Lock()
	defer state.closeMu.Unlock()

	if state.closed {
		return nil
	}
	state.closed = true
	state.info.Status = "closed"
	state.broadcast(Event{Type: "status", Data: "closed"})
	_ = state.session.Close()
	_ = state.client.Close()

	s.mu.Lock()
	delete(s.sessions, state.info.ID)
	s.mu.Unlock()

	state.subsMu.Lock()
	for ch := range state.subscribers {
		close(ch)
		delete(state.subscribers, ch)
	}
	state.subsMu.Unlock()
	return nil
}

func (s *sessionState) appendOutput(data string) {
	s.backlogMu.Lock()
	s.backlog.WriteString(data)
	if s.backlog.Len() > 256*1024 {
		raw := s.backlog.Bytes()
		s.backlog.Reset()
		s.backlog.Write(raw[len(raw)-192*1024:])
	}
	s.backlogMu.Unlock()
	s.broadcast(Event{Type: "output", Data: data})
}

func (s *sessionState) snapshot() string {
	s.backlogMu.Lock()
	defer s.backlogMu.Unlock()
	return s.backlog.String()
}

func (s *sessionState) broadcast(event Event) {
	s.subsMu.RLock()
	defer s.subsMu.RUnlock()
	for ch := range s.subscribers {
		select {
		case ch <- event:
		default:
		}
	}
}

func (s *Service) CloseAll() error {
	s.mu.RLock()
	states := make([]*sessionState, 0, len(s.sessions))
	for _, state := range s.sessions {
		states = append(states, state)
	}
	s.mu.RUnlock()

	for _, state := range states {
		_ = s.closeState(state)
	}
	return nil
}
