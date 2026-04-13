package hostmgr

import (
	"context"
	"strings"

	"sshgui/internal/execx"
	"sshgui/internal/model"
)

type CapabilityService struct {
	runner *execx.Runner
}

func NewCapabilityService(runner *execx.Runner) *CapabilityService {
	return &CapabilityService{runner: runner}
}

func (c *CapabilityService) TestConnection(ctx context.Context, host model.Host) error {
	_, err := c.runner.Run(ctx, host, "printf connected")
	return err
}

func (c *CapabilityService) ProbeCapabilities(ctx context.Context, host model.Host) (model.HostCapability, error) {
	capability := model.HostCapability{
		HostID:    host.ID,
		Reachable: true,
	}

	cmd := `printf "platform="; uname -s; printf "\npython3="; command -v python3 >/dev/null && echo yes || echo no; printf "docker="; command -v docker >/dev/null && echo yes || echo no; printf "nvidia="; command -v nvidia-smi >/dev/null && echo yes || echo no`
	res, err := c.runner.Run(ctx, host, cmd)
	if err != nil {
		capability.Reachable = false
		capability.Message = err.Error()
		return capability, err
	}

	for _, line := range strings.Split(res.Stdout, "\n") {
		if strings.HasPrefix(line, "platform=") {
			capability.RemotePlatform = strings.TrimPrefix(line, "platform=")
		}
		if line == "python3=yes" {
			capability.Python3 = true
		}
		if line == "docker=yes" {
			capability.Docker = true
		}
		if line == "nvidia=yes" {
			capability.NvidiaSMI = true
		}
	}
	capability.Message = "ok"
	return capability, nil
}
