package app

import (
	"fmt"

	"sshgui/internal/config"
	"sshgui/internal/containerfs"
	"sshgui/internal/dockerx"
	"sshgui/internal/execx"
	"sshgui/internal/fsx"
	"sshgui/internal/hostmgr"
	"sshgui/internal/httpapi"
	"sshgui/internal/metrics"
	"sshgui/internal/sshcore"
	"sshgui/internal/store"
	"sshgui/internal/stream"
	"sshgui/internal/terminalx"
	"sshgui/internal/tunnelx"
)

func Bootstrap(configPath string) (*App, error) {
	cfg, err := config.Load(configPath)
	if err != nil {
		return nil, err
	}

	hostStore := store.NewFileHostStore(cfg.Paths.HostsFile)
	tunnelStore := store.NewMemoryTunnelStore()
	jobStore := store.NewMemoryJobStore()
	sshPool := sshcore.NewPool()
	runner := execx.NewRunner(sshPool)
	broker := stream.NewBroker()

	capabilityConnector := hostmgr.NewCapabilityService(runner)
	hostService := hostmgr.NewService(hostStore, capabilityConnector)
	fsService := fsx.NewService(hostService, runner, cfg.Paths.ScriptsDir)
	containerFSService := containerfs.NewService(hostService, runner)
	dockerService := dockerx.NewService(hostService, runner)
	metricsService := metrics.NewService(hostService, runner, cfg.Paths.ScriptsDir)
	tunnelService := tunnelx.NewService(hostService, sshPool)
	terminalService := terminalx.NewService(hostService)

	app := &App{
		Config:             cfg,
		HostStore:          hostStore,
		TunnelStore:        tunnelStore,
		JobStore:           jobStore,
		HostService:        hostService,
		FSService:          fsService,
		ContainerFSService: containerFSService,
		DockerService:      dockerService,
		MetricsService:     metricsService,
		TunnelService:      tunnelService,
		TerminalService:    terminalService,
		Broker:             broker,
		shutdownFns: []func() error{
			terminalService.CloseAll,
			tunnelService.CloseAll,
			sshPool.Close,
		},
	}

	router, err := httpapi.NewRouter(httpapi.Dependencies{
		Config:             cfg,
		HostService:        hostService,
		FSService:          fsService,
		ContainerFSService: containerFSService,
		DockerService:      dockerService,
		MetricsService:     metricsService,
		TunnelService:      tunnelService,
		TerminalService:    terminalService,
		Broker:             broker,
	})
	if err != nil {
		return nil, fmt.Errorf("build router: %w", err)
	}
	app.Router = router
	return app, nil
}
