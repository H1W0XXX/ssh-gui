package httpapi

import (
	"context"
	"net/http"
)

func (s *Server) handleUIConfig(w http.ResponseWriter, _ *http.Request) {
	writeJSON(w, http.StatusOK, map[string]any{
		"title":           s.deps.Config.UI.Title,
		"defaultLanguage": s.deps.Config.UI.DefaultLanguage,
		"defaultTheme":    s.deps.Config.UI.DefaultTheme,
	})
}

func (s *Server) handleHosts(w http.ResponseWriter, _ *http.Request) {
	hosts, err := s.deps.HostService.ListHosts()
	if err != nil {
		writeError(w, http.StatusInternalServerError, err.Error())
		return
	}
	writeJSON(w, http.StatusOK, hosts)
}

func (s *Server) handleHostCapabilities(w http.ResponseWriter, r *http.Request) {
	hostID := r.URL.Query().Get("host")
	if hostID == "" {
		writeError(w, http.StatusBadRequest, "缺少 host 参数")
		return
	}

	capability, err := s.deps.HostService.Capabilities(context.Background(), hostID)
	if err != nil {
		writeError(w, http.StatusBadGateway, err.Error())
		return
	}
	writeJSON(w, http.StatusOK, capability)
}
