package app

import (
	"net/http"

	"sshgui/internal/config"
	"sshgui/internal/containerfs"
	"sshgui/internal/dockerx"
	"sshgui/internal/fsx"
	"sshgui/internal/hostmgr"
	"sshgui/internal/metrics"
	"sshgui/internal/store"
	"sshgui/internal/stream"
	"sshgui/internal/terminalx"
	"sshgui/internal/tunnelx"
)

type App struct {
	Config             config.Config
	Router             http.Handler
	HostStore          store.HostStore
	TunnelStore        store.TunnelStore
	JobStore           store.JobStore
	HostService        *hostmgr.Service
	FSService          *fsx.Service
	ContainerFSService *containerfs.Service
	DockerService      *dockerx.Service
	MetricsService     *metrics.Service
	TunnelService      *tunnelx.Service
	TerminalService    *terminalx.Service
	Broker             *stream.Broker
	shutdownFns        []func() error
}
