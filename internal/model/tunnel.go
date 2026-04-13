package model

type TunnelDirection string

const (
	TunnelDirectionLocal  TunnelDirection = "local"
	TunnelDirectionRemote TunnelDirection = "remote"
)

type Tunnel struct {
	ID         string          `json:"id"`
	Name       string          `json:"name"`
	HostID     string          `json:"hostId"`
	Direction  TunnelDirection `json:"direction"`
	ListenAddr string          `json:"listenAddr"`
	TargetAddr string          `json:"targetAddr"`
	Status     string          `json:"status"`
	Warning    string          `json:"warning,omitempty"`
}
