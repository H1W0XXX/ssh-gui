package sshcore

import (
	"fmt"
	"os"

	"golang.org/x/crypto/ssh"

	"sshgui/internal/model"
)

func BuildClientConfig(host model.Host) (*ssh.ClientConfig, error) {
	auth, err := buildAuthMethods(host)
	if err != nil {
		return nil, err
	}

	callback, err := buildHostKeyCallback(host)
	if err != nil {
		return nil, err
	}

	return &ssh.ClientConfig{
		User:            host.User,
		Auth:            auth,
		HostKeyCallback: callback,
		Timeout:         defaultDialTimeout,
	}, nil
}

func buildAuthMethods(host model.Host) ([]ssh.AuthMethod, error) {
	switch host.Auth.Type {
	case model.AuthTypePassword:
		return []ssh.AuthMethod{ssh.Password(host.Auth.Password)}, nil
	case model.AuthTypePrivateKey:
		keyBytes, err := os.ReadFile(host.Auth.KeyPath)
		if err != nil {
			return nil, fmt.Errorf("read private key: %w", err)
		}

		var signer ssh.Signer
		if host.Auth.Passphrase != "" {
			signer, err = ssh.ParsePrivateKeyWithPassphrase(keyBytes, []byte(host.Auth.Passphrase))
		} else {
			signer, err = ssh.ParsePrivateKey(keyBytes)
		}
		if err != nil {
			return nil, fmt.Errorf("parse private key: %w", err)
		}
		return []ssh.AuthMethod{ssh.PublicKeys(signer)}, nil
	default:
		return nil, ErrUnsupportedAuth
	}
}
