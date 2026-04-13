package execx

import (
	"context"

	"sshgui/internal/model"
	"sshgui/internal/sshcore"
)

type Runner struct {
	pool *sshcore.Pool
}

func NewRunner(pool *sshcore.Pool) *Runner {
	return &Runner{pool: pool}
}

func (r *Runner) Run(ctx context.Context, host model.Host, command string) (Result, error) {
	res, err := sshcore.Run(ctx, r.pool, host, command)
	if err != nil {
		return Result{}, err
	}
	return Result{
		Stdout:   res.Stdout,
		Stderr:   res.Stderr,
		ExitCode: res.ExitCode,
	}, nil
}
