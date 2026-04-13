package httpapi

import (
	"context"
	"net/http"
)

func (s *Server) handleDockerImages(w http.ResponseWriter, r *http.Request) {
	hostID := r.URL.Query().Get("host")
	if hostID == "" {
		writeError(w, http.StatusBadRequest, "缺少 host 参数")
		return
	}

	images, err := s.deps.DockerService.ListImages(context.Background(), hostID)
	if err != nil {
		writeError(w, http.StatusBadGateway, err.Error())
		return
	}
	writeJSON(w, http.StatusOK, images)
}

func (s *Server) handleDockerContainers(w http.ResponseWriter, r *http.Request) {
	hostID := r.URL.Query().Get("host")
	if hostID == "" {
		writeError(w, http.StatusBadRequest, "缺少 host 参数")
		return
	}

	containers, err := s.deps.DockerService.ListContainers(context.Background(), hostID)
	if err != nil {
		writeError(w, http.StatusBadGateway, err.Error())
		return
	}
	writeJSON(w, http.StatusOK, containers)
}
