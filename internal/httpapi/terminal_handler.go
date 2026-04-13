package httpapi

import (
	"context"
	"encoding/json"
	"net/http"
	"strings"
	"time"

	"sshgui/internal/stream"
)

type createTerminalRequest struct {
	HostID  string `json:"hostId"`
	Cols    int    `json:"cols"`
	Rows    int    `json:"rows"`
	Command string `json:"command"`
	Title   string `json:"title"`
}

type terminalInputRequest struct {
	SessionID string `json:"sessionId"`
	Data      string `json:"data"`
}

type terminalResizeRequest struct {
	SessionID string `json:"sessionId"`
	Cols      int    `json:"cols"`
	Rows      int    `json:"rows"`
}

func (s *Server) handleTerminals(w http.ResponseWriter, r *http.Request) {
	switch r.Method {
	case http.MethodGet:
		writeJSON(w, http.StatusOK, s.deps.TerminalService.List())
	case http.MethodPost:
		var req createTerminalRequest
		if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
			writeError(w, http.StatusBadRequest, "终端创建参数无效")
			return
		}
		session, err := s.deps.TerminalService.Create(context.Background(), req.HostID, req.Cols, req.Rows, req.Command, req.Title)
		if err != nil {
			writeError(w, http.StatusBadGateway, err.Error())
			return
		}
		writeJSON(w, http.StatusOK, session)
	default:
		writeError(w, http.StatusMethodNotAllowed, "method not allowed")
	}
}

func (s *Server) handleTerminalInput(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		writeError(w, http.StatusMethodNotAllowed, "method not allowed")
		return
	}
	var req terminalInputRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		writeError(w, http.StatusBadRequest, "终端输入参数无效")
		return
	}
	if err := s.deps.TerminalService.SendInput(context.Background(), req.SessionID, req.Data); err != nil {
		writeError(w, http.StatusBadGateway, err.Error())
		return
	}
	writeJSON(w, http.StatusOK, map[string]bool{"sent": true})
}

func (s *Server) handleTerminalResize(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		writeError(w, http.StatusMethodNotAllowed, "method not allowed")
		return
	}
	var req terminalResizeRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		writeError(w, http.StatusBadRequest, "终端尺寸参数无效")
		return
	}
	if err := s.deps.TerminalService.Resize(context.Background(), req.SessionID, req.Cols, req.Rows); err != nil {
		writeError(w, http.StatusBadGateway, err.Error())
		return
	}
	writeJSON(w, http.StatusOK, map[string]bool{"resized": true})
}

func (s *Server) handleTerminalStream(w http.ResponseWriter, r *http.Request) {
	sessionID := r.URL.Query().Get("session")
	if sessionID == "" {
		writeError(w, http.StatusBadRequest, "缺少 session 参数")
		return
	}

	w.Header().Set("Content-Type", "text/event-stream")
	w.Header().Set("Cache-Control", "no-cache")
	w.Header().Set("Connection", "keep-alive")

	ch, snapshot, cancel, err := s.deps.TerminalService.Subscribe(sessionID)
	if err != nil {
		writeError(w, http.StatusNotFound, err.Error())
		return
	}
	defer cancel()

	if snapshot != "" {
		_ = stream.WriteSSE(w, "snapshot", map[string]string{"data": snapshot})
	}
	ticker := time.NewTicker(15 * time.Second)
	defer ticker.Stop()
	for {
		select {
		case <-r.Context().Done():
			return
		case event, ok := <-ch:
			if !ok {
				return
			}
			_ = stream.WriteSSE(w, event.Type, map[string]string{"data": event.Data})
		case <-ticker.C:
			_ = stream.WriteSSE(w, "ping", map[string]string{"time": time.Now().Format(time.RFC3339)})
		}
	}
}

func (s *Server) handleTerminalDetail(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodDelete {
		writeError(w, http.StatusMethodNotAllowed, "method not allowed")
		return
	}
	sessionID := strings.TrimPrefix(r.URL.Path, "/api/terminals/")
	if sessionID == "" {
		writeError(w, http.StatusBadRequest, "缺少终端会话 ID")
		return
	}
	if err := s.deps.TerminalService.Close(context.Background(), sessionID); err != nil {
		writeError(w, http.StatusBadGateway, err.Error())
		return
	}
	writeJSON(w, http.StatusOK, map[string]bool{"closed": true})
}
