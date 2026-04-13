package metrics

import (
	"context"
	"encoding/json"
	"fmt"
	"path/filepath"
	"sync"
	"time"

	"sshgui/internal/execx"
	"sshgui/internal/model"
)

type HostGetter interface {
	GetHost(id string) (model.Host, error)
}

type Service struct {
	hosts      HostGetter
	runner     *execx.Runner
	scriptsDir string
	mu         sync.Mutex
	lastNet    map[string]netSample
}

type netSample struct {
	rx uint64
	tx uint64
	at time.Time
}

func NewService(hosts HostGetter, runner *execx.Runner, scriptsDir string) *Service {
	return &Service{
		hosts:      hosts,
		runner:     runner,
		scriptsDir: scriptsDir,
		lastNet:    make(map[string]netSample),
	}
}

func (s *Service) Snapshot(ctx context.Context, hostID string, mountPath string, netInterface string) (model.MetricsSnapshot, error) {
	host, err := s.hosts.GetHost(hostID)
	if err != nil {
		return model.MetricsSnapshot{}, err
	}
	if mountPath == "" {
		mountPath = "/"
	}

	res, err := s.runner.RunPythonScript(ctx, host, filepath.Join(s.scriptsDir, "system_probe.py"), mountPath, netInterface)
	if err != nil {
		return model.MetricsSnapshot{}, err
	}
	if res.ExitCode != 0 {
		return model.MetricsSnapshot{}, fmt.Errorf("metrics probe failed: %s", res.Stderr)
	}

	var snapshot model.MetricsSnapshot
	if err := json.Unmarshal([]byte(res.Stdout), &snapshot); err != nil {
		return model.MetricsSnapshot{}, fmt.Errorf("decode metrics snapshot: %w", err)
	}
	snapshot.HostID = hostID
	if snapshot.MountPath == "" {
		snapshot.MountPath = mountPath
	}
	s.applyNetworkRates(hostID, &snapshot)
	return snapshot, nil
}

func (s *Service) applyNetworkRates(hostID string, snapshot *model.MetricsSnapshot) {
	if snapshot.NetInterface == "" {
		return
	}

	key := hostID + "::" + snapshot.NetInterface
	now := time.Now()

	s.mu.Lock()
	defer s.mu.Unlock()

	if previous, ok := s.lastNet[key]; ok {
		seconds := now.Sub(previous.at).Seconds()
		if seconds > 0 {
			if snapshot.NetRxBytes >= previous.rx {
				snapshot.NetRxRate = float64(snapshot.NetRxBytes-previous.rx) / seconds
			}
			if snapshot.NetTxBytes >= previous.tx {
				snapshot.NetTxRate = float64(snapshot.NetTxBytes-previous.tx) / seconds
			}
		}
	}

	s.lastNet[key] = netSample{
		rx: snapshot.NetRxBytes,
		tx: snapshot.NetTxBytes,
		at: now,
	}
}
