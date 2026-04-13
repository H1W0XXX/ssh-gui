package model

type ContainerPathInfo struct {
	HostID      string `json:"hostId"`
	Container   string `json:"container"`
	Path        string `json:"path"`
	Name        string `json:"name"`
	IsDir       bool   `json:"isDir"`
	Exists      bool   `json:"exists"`
	SizeBytes   int64  `json:"sizeBytes"`
	WarnLarge   bool   `json:"warnLarge"`
	WarnMessage string `json:"warnMessage,omitempty"`
}
