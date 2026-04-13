package httpapi

import (
	"net/http"
	"time"

	"sshgui/internal/stream"
)

func (s *Server) handleEvents(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "text/event-stream")
	w.Header().Set("Cache-Control", "no-cache")
	w.Header().Set("Connection", "keep-alive")

	ch := s.deps.Broker.Subscribe()
	defer s.deps.Broker.Unsubscribe(ch)

	ticker := time.NewTicker(15 * time.Second)
	defer ticker.Stop()

	_ = stream.WriteSSE(w, "hello", map[string]string{"message": "stream connected"})

	for {
		select {
		case <-r.Context().Done():
			return
		case event := <-ch:
			_ = stream.WriteSSE(w, event.Type, event.Data)
		case <-ticker.C:
			_ = stream.WriteSSE(w, "ping", map[string]string{"time": time.Now().Format(time.RFC3339)})
		}
	}
}
