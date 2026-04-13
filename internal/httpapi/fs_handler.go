package httpapi

import (
	"context"
	"net/http"
)

func (s *Server) handleFSList(w http.ResponseWriter, r *http.Request) {
	hostID := r.URL.Query().Get("host")
	path := r.URL.Query().Get("path")
	if hostID == "" || path == "" {
		writeError(w, http.StatusBadRequest, "缺少 host 或 path 参数")
		return
	}

	listing, err := s.deps.FSService.ListDir(context.Background(), hostID, path)
	if err != nil {
		writeError(w, http.StatusBadGateway, err.Error())
		return
	}
	writeJSON(w, http.StatusOK, listing)
}

func (s *Server) handleFSRead(w http.ResponseWriter, r *http.Request) {
	hostID := r.URL.Query().Get("host")
	path := r.URL.Query().Get("path")
	if hostID == "" || path == "" {
		writeError(w, http.StatusBadRequest, "缺少 host 或 path 参数")
		return
	}

	content, err := s.deps.FSService.ReadFile(context.Background(), hostID, path)
	if err != nil {
		writeError(w, http.StatusBadGateway, err.Error())
		return
	}
	writeJSON(w, http.StatusOK, content)
}

func (s *Server) handleFSStat(w http.ResponseWriter, r *http.Request) {
	hostID := r.URL.Query().Get("host")
	path := r.URL.Query().Get("path")
	if hostID == "" || path == "" {
		writeError(w, http.StatusBadRequest, "缺少 host 或 path 参数")
		return
	}

	entry, err := s.deps.FSService.StatPath(context.Background(), hostID, path)
	if err != nil {
		writeError(w, http.StatusBadGateway, err.Error())
		return
	}
	writeJSON(w, http.StatusOK, entry)
}
