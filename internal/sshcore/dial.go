package sshcore

import (
	"fmt"
	"net"
	"strconv"

	"golang.org/x/crypto/ssh"

	"sshgui/internal/model"
)

func Dial(host model.Host) (*ssh.Client, error) {
	cfg, err := BuildClientConfig(host)
	if err != nil {
		return nil, err
	}

	var lastErr error
	for _, addr := range dialAddresses(host) {
		client, err := ssh.Dial("tcp", addr, cfg)
		if err == nil {
			return client, nil
		}
		lastErr = err
	}

	if lastErr == nil {
		lastErr = fmt.Errorf("no ssh dial address for host %s", host.ID)
	}
	return nil, lastErr
}

func dialAddresses(host model.Host) []string {
	addresses := []string{
		net.JoinHostPort(host.Host, strconv.Itoa(host.Port)),
	}
	if host.LanHost != "" && host.LanPort > 0 {
		lan := net.JoinHostPort(host.LanHost, strconv.Itoa(host.LanPort))
		if lan != addresses[0] {
			addresses = append(addresses, lan)
		}
	}
	return addresses
}
