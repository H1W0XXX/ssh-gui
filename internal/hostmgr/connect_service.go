package hostmgr

import (
	"context"

	"sshgui/internal/execx"
	"sshgui/internal/model"
)

type SSHConnector struct {
	runner *execx.Runner
}

func NewSSHConnector(runner *execx.Runner) *SSHConnector {
	return &SSHConnector{runner: runner}
}

func (c *SSHConnector) TestConnection(ctx context.Context, host model.Host) error {
	_, err := c.runner.Run(ctx, host, "printf connected")
	return err
}
