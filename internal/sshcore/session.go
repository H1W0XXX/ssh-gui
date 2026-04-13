package sshcore

import (
	"bytes"
	"context"
	"fmt"
	"io"
	"strings"
	"sync"

	"golang.org/x/crypto/ssh"

	"sshgui/internal/model"
)

type Result struct {
	Stdout   string
	Stderr   string
	ExitCode int
}

func Run(ctx context.Context, pool *Pool, host model.Host, command string) (Result, error) {
	return runWithClient(ctx, pool, host, command, false)
}

func runWithClient(ctx context.Context, pool *Pool, host model.Host, command string, retried bool) (Result, error) {
	client, err := pool.Get(host)
	if err != nil {
		return Result{}, err
	}

	session, err := client.NewSession()
	if err != nil {
		if !retried {
			pool.Evict(host.ID)
			return runWithClient(ctx, pool, host, command, true)
		}
		return Result{}, fmt.Errorf("new session: %w", err)
	}
	defer session.Close()

	var stdoutBuf bytes.Buffer
	var stderrBuf bytes.Buffer

	stdout, err := session.StdoutPipe()
	if err != nil {
		return Result{}, fmt.Errorf("stdout pipe: %w", err)
	}
	stderr, err := session.StderrPipe()
	if err != nil {
		return Result{}, fmt.Errorf("stderr pipe: %w", err)
	}

	if err := session.Start("sh -c " + shellQuote(command)); err != nil {
		if !retried {
			pool.Evict(host.ID)
			return runWithClient(ctx, pool, host, command, true)
		}
		return Result{}, fmt.Errorf("start remote command: %w", err)
	}

	done := make(chan error, 1)
	var wg sync.WaitGroup
	wg.Add(2)
	go func() {
		defer wg.Done()
		_, _ = io.Copy(&stdoutBuf, stdout)
	}()
	go func() {
		defer wg.Done()
		_, _ = io.Copy(&stderrBuf, stderr)
	}()
	go func() {
		done <- session.Wait()
	}()

	select {
	case <-ctx.Done():
		_ = session.Signal(ssh.SIGKILL)
		return Result{}, ctx.Err()
	case err := <-done:
		wg.Wait()
		result := Result{
			Stdout:   stdoutBuf.String(),
			Stderr:   stderrBuf.String(),
			ExitCode: 0,
		}
		if err != nil {
			if exitErr, ok := err.(*ssh.ExitError); ok {
				result.ExitCode = exitErr.ExitStatus()
				return result, nil
			}
			if !retried {
				pool.Evict(host.ID)
				return runWithClient(ctx, pool, host, command, true)
			}
			return result, err
		}
		return result, nil
	}
}

func shellQuote(value string) string {
	return "'" + strings.ReplaceAll(value, "'", `'"'"'`) + "'"
}
