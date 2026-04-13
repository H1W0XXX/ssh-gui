package httpapi

import (
	"context"
	"encoding/json"
	"net/http"
	"strings"

	"sshgui/internal/model"
	"sshgui/internal/tunnelx"
)

type createTunnelRequest struct {
	Name       string                `json:"name"`
	HostID     string                `json:"hostId"`
	Direction  model.TunnelDirection `json:"direction"`
	ListenAddr string                `json:"listenAddr"`
	TargetAddr string                `json:"targetAddr"`
}

func (s *Server) handleTunnels(w http.ResponseWriter, r *http.Request) {
	switch r.Method {
	case http.MethodGet:
		writeJSON(w, http.StatusOK, s.deps.TunnelService.List())
	case http.MethodPost:
		var req createTunnelRequest
		if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
			writeError(w, http.StatusBadRequest, "隧道参数无效")
			return
		}
		tunnel, err := s.deps.TunnelService.Create(context.Background(), tunnelx.CreateRequest{
			Name:       req.Name,
			HostID:     req.HostID,
			Direction:  req.Direction,
			ListenAddr: req.ListenAddr,
			TargetAddr: req.TargetAddr,
		})
		if err != nil {
			writeError(w, http.StatusBadGateway, err.Error())
			return
		}
		writeJSON(w, http.StatusOK, tunnel)
	default:
		writeError(w, http.StatusMethodNotAllowed, "method not allowed")
	}
}

func (s *Server) handleTunnelDetail(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodDelete {
		writeError(w, http.StatusMethodNotAllowed, "method not allowed")
		return
	}
	id := strings.TrimPrefix(r.URL.Path, "/api/tunnels/")
	if id == "" {
		writeError(w, http.StatusBadRequest, "缺少隧道 ID")
		return
	}
	if err := s.deps.TunnelService.Close(context.Background(), id); err != nil {
		writeError(w, http.StatusBadGateway, err.Error())
		return
	}
	writeJSON(w, http.StatusOK, map[string]bool{"closed": true})
}
