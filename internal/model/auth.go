package model

type AuthType string

const (
	AuthTypePassword   AuthType = "password"
	AuthTypePrivateKey AuthType = "private_key"
)

type AuthConfig struct {
	Type       AuthType `yaml:"type" json:"type"`
	Password   string   `yaml:"password,omitempty" json:"password,omitempty"`
	KeyPath    string   `yaml:"key_path,omitempty" json:"keyPath,omitempty"`
	Passphrase string   `yaml:"passphrase,omitempty" json:"passphrase,omitempty"`
}

type HostKeyMode string

const (
	HostKeyModeStrict      HostKeyMode = "strict"
	HostKeyModeFingerprint HostKeyMode = "fingerprint"
	HostKeyModeInsecure    HostKeyMode = "insecure"
)

type HostKeyConfig struct {
	Mode              HostKeyMode `yaml:"mode" json:"mode"`
	KnownHostsPath    string      `yaml:"known_hosts_path,omitempty" json:"knownHostsPath,omitempty"`
	FingerprintSHA256 string      `yaml:"fingerprint_sha256,omitempty" json:"fingerprintSHA256,omitempty"`
}
