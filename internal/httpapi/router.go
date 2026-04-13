package httpapi

import (
	"context"
	"io"
	"net/http"
	"os"
	"path/filepath"
	"strings"
	"time"

	"sshgui/internal/config"
	"sshgui/internal/containerfs"
	"sshgui/internal/fsx"
	"sshgui/internal/model"
	"sshgui/internal/stream"
	"sshgui/internal/terminalx"
	"sshgui/internal/tunnelx"
	webui "sshgui/web"
)

type Dependencies struct {
	Config      config.Config
	HostService interface {
		ListHosts() ([]model.HostSummary, error)
		Capabilities(context.Context, string) (model.HostCapability, error)
	}
	FSService interface {
		ListDir(context.Context, string, string) (model.DirectoryListing, error)
		ReadFile(context.Context, string, string) (model.FileContent, error)
		StatPath(context.Context, string, string) (model.FileEntry, error)
		Download(context.Context, string, string) (*fsx.DownloadStream, error)
		Upload(context.Context, string, string, string, io.Reader) error
	}
	ContainerFSService interface {
		ListDir(context.Context, string, string, string) (model.DirectoryListing, error)
		ReadFile(context.Context, string, string, string) (model.FileContent, error)
		InspectPath(context.Context, string, string, string) (model.ContainerPathInfo, error)
		Download(context.Context, string, string, string) (*containerfs.DownloadStream, error)
		UploadFile(context.Context, string, string, string, string, io.Reader, int64) error
		BuildExecCommand(string) string
	}
	TerminalService interface {
		Create(context.Context, string, int, int, string, string) (model.TerminalSession, error)
		List() []model.TerminalSession
		SendInput(context.Context, string, string) error
		Resize(context.Context, string, int, int) error
		Close(context.Context, string) error
		Subscribe(string) (<-chan terminalx.Event, string, func(), error)
	}
	DockerService interface {
		ListImages(context.Context, string) ([]model.DockerImage, error)
		ListContainers(context.Context, string) ([]model.Container, error)
	}
	MetricsService interface {
		Snapshot(context.Context, string, string, string) (model.MetricsSnapshot, error)
	}
	TunnelService interface {
		List() []model.Tunnel
		Create(context.Context, tunnelx.CreateRequest) (model.Tunnel, error)
		Close(context.Context, string) error
	}
	Broker *stream.Broker
}

type Server struct {
	deps Dependencies
	mux  *http.ServeMux
}

func NewRouter(deps Dependencies) (http.Handler, error) {
	server := &Server{
		deps: deps,
		mux:  http.NewServeMux(),
	}
	server.routes()
	return withMiddleware(server.mux), nil
}

func (s *Server) routes() {
	s.mux.HandleFunc("/api/health", s.handleHealth)
	s.mux.HandleFunc("/api/ui/config", s.handleUIConfig)
	s.mux.HandleFunc("/api/hosts", s.handleHosts)
	s.mux.HandleFunc("/api/hosts/capabilities", s.handleHostCapabilities)
	s.mux.HandleFunc("/api/fs/list", s.handleFSList)
	s.mux.HandleFunc("/api/fs/read", s.handleFSRead)
	s.mux.HandleFunc("/api/fs/stat", s.handleFSStat)
	s.mux.HandleFunc("/api/fs/download", s.handleFSDownload)
	s.mux.HandleFunc("/api/fs/upload", s.handleFSUpload)
	s.mux.HandleFunc("/api/containerfs/inspect", s.handleContainerFSInspect)
	s.mux.HandleFunc("/api/containerfs/list", s.handleContainerFSList)
	s.mux.HandleFunc("/api/containerfs/read", s.handleContainerFSRead)
	s.mux.HandleFunc("/api/containerfs/download", s.handleContainerFSDownload)
	s.mux.HandleFunc("/api/containerfs/upload", s.handleContainerFSUpload)
	s.mux.HandleFunc("/api/terminals", s.handleTerminals)
	s.mux.HandleFunc("/api/terminals/input", s.handleTerminalInput)
	s.mux.HandleFunc("/api/terminals/resize", s.handleTerminalResize)
	s.mux.HandleFunc("/api/terminals/stream", s.handleTerminalStream)
	s.mux.HandleFunc("/api/terminals/", s.handleTerminalDetail)
	s.mux.HandleFunc("/api/docker/images", s.handleDockerImages)
	s.mux.HandleFunc("/api/docker/containers", s.handleDockerContainers)
	s.mux.HandleFunc("/api/metrics/snapshot", s.handleMetricsSnapshot)
	s.mux.HandleFunc("/api/tunnels", s.handleTunnels)
	s.mux.HandleFunc("/api/tunnels/", s.handleTunnelDetail)
	s.mux.HandleFunc("/api/events/stream", s.handleEvents)

	fileServer := http.FileServer(resolveWebFS(s.deps.Config.Paths.WebDir))
	s.mux.HandleFunc("/", func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path == "/" {
			http.Redirect(w, r, "/hosts.html", http.StatusFound)
			return
		}
		if filepath.Ext(r.URL.Path) == "" {
			http.NotFound(w, r)
			return
		}
		fileServer.ServeHTTP(w, r)
	})
}

func resolveWebFS(webDir string) http.FileSystem {
	if strings.TrimSpace(webDir) == "" || strings.EqualFold(strings.TrimSpace(webDir), "embedded") {
		return webui.FileSystem()
	}
	if info, err := os.Stat(webDir); err == nil && info.IsDir() {
		return http.Dir(webDir)
	}
	return webui.FileSystem()
}

func (s *Server) handleHealth(w http.ResponseWriter, _ *http.Request) {
	writeJSON(w, http.StatusOK, map[string]any{
		"service": "ssh-gui",
		"time":    time.Now(),
	})
}
