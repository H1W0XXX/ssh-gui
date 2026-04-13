package model

type GPUMetric struct {
	Name           string  `json:"name"`
	UtilizationGPU float64 `json:"utilizationGpu"`
	MemoryUsed     uint64  `json:"memoryUsed"`
	MemoryTotal    uint64  `json:"memoryTotal"`
}

type MetricsSnapshot struct {
	HostID              string      `json:"hostId"`
	MountPath           string      `json:"mountPath"`
	AvailableMountPaths []string    `json:"availableMountPaths"`
	NetInterface        string      `json:"netInterface"`
	AvailableInterfaces []string    `json:"availableInterfaces"`
	CPUPercent          float64     `json:"cpuPercent"`
	MemoryUsed          uint64      `json:"memoryUsed"`
	MemoryTotal         uint64      `json:"memoryTotal"`
	DiskUsed            uint64      `json:"diskUsed"`
	DiskTotal           uint64      `json:"diskTotal"`
	NetRxBytes          uint64      `json:"netRxBytes"`
	NetTxBytes          uint64      `json:"netTxBytes"`
	NetRxRate           float64     `json:"netRxRate"`
	NetTxRate           float64     `json:"netTxRate"`
	LoadAverage         string      `json:"loadAverage"`
	Users               []string    `json:"users"`
	GPUs                []GPUMetric `json:"gpus,omitempty"`
}
