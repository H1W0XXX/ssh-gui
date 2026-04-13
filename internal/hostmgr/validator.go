package hostmgr

import (
	"fmt"

	"sshgui/internal/model"
)

func ValidateHost(host model.Host) error {
	if host.ID == "" {
		return fmt.Errorf("host id is required")
	}
	if host.Name == "" {
		return fmt.Errorf("host name is required")
	}
	if host.Host == "" {
		return fmt.Errorf("host address is required")
	}
	if host.Port == 0 {
		return fmt.Errorf("host port is required")
	}
	if host.User == "" {
		return fmt.Errorf("host user is required")
	}
	return nil
}
