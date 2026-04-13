package model

type Host struct {
	ID      string        `yaml:"id" json:"id"`
	Name    string        `yaml:"name" json:"name"`
	Remark  string        `yaml:"remark,omitempty" json:"remark,omitempty"`
	Host    string        `yaml:"host" json:"host"`
	Port    int           `yaml:"port" json:"port"`
	LanHost string        `yaml:"lanHost,omitempty" json:"lanHost,omitempty"`
	LanPort int           `yaml:"lanPort,omitempty" json:"lanPort,omitempty"`
	User    string        `yaml:"user" json:"user"`
	Auth    AuthConfig    `yaml:"auth" json:"auth"`
	HostKey HostKeyConfig `yaml:"host_key" json:"hostKey"`
}

type HostSummary struct {
	ID     string `json:"id"`
	Name   string `json:"name"`
	Remark string `json:"remark,omitempty"`
	Host   string `json:"host"`
	Port   int    `json:"port"`
	User   string `json:"user"`
}

type HostCapability struct {
	HostID         string `json:"hostId"`
	Reachable      bool   `json:"reachable"`
	Python3        bool   `json:"python3"`
	Docker         bool   `json:"docker"`
	NvidiaSMI      bool   `json:"nvidiaSmi"`
	RemotePlatform string `json:"remotePlatform"`
	Message        string `json:"message"`
}
