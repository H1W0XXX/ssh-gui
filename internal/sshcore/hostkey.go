package sshcore

import (
	"fmt"
	"net"
	"strings"
	"time"

	"golang.org/x/crypto/ssh"
	"golang.org/x/crypto/ssh/knownhosts"

	"sshgui/internal/model"
)

const defaultDialTimeout = 8 * time.Second

func buildHostKeyCallback(host model.Host) (ssh.HostKeyCallback, error) {
	switch host.HostKey.Mode {
	case model.HostKeyModeStrict:
		if host.HostKey.KnownHostsPath == "" {
			return nil, fmt.Errorf("host %s strict mode requires known_hosts_path", host.ID)
		}
		return knownhosts.New(host.HostKey.KnownHostsPath)
	case model.HostKeyModeFingerprint:
		if host.HostKey.FingerprintSHA256 == "" {
			return nil, fmt.Errorf("host %s fingerprint mode requires fingerprint_sha256", host.ID)
		}
		expected := strings.TrimSpace(host.HostKey.FingerprintSHA256)
		return func(_ string, _ net.Addr, key ssh.PublicKey) error {
			actual := ssh.FingerprintSHA256(key)
			if actual != expected {
				return fmt.Errorf("host key fingerprint mismatch: want %s got %s", expected, actual)
			}
			return nil
		}, nil
	case "", model.HostKeyModeInsecure:
		return ssh.InsecureIgnoreHostKey(), nil
	default:
		return nil, fmt.Errorf("unsupported host key mode %q", host.HostKey.Mode)
	}
}
