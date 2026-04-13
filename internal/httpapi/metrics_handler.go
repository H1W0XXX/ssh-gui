package httpapi

import (
	"context"
	"net/http"
)

func (s *Server) handleMetricsSnapshot(w http.ResponseWriter, r *http.Request) {
	hostID := r.URL.Query().Get("host")
	if hostID == "" {
		writeError(w, http.StatusBadRequest, "缺少 host 参数")
		return
	}
	mountPath := r.URL.Query().Get("mount")
	if mountPath == "" {
		mountPath = "/"
	}
	netInterface := r.URL.Query().Get("iface")

	snapshot, err := s.deps.MetricsService.Snapshot(context.Background(), hostID, mountPath, netInterface)
	if err != nil {
		writeError(w, http.StatusBadGateway, err.Error())
		return
	}
	writeJSON(w, http.StatusOK, snapshot)
}
