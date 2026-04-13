package model

type DockerImage struct {
	Repository string `json:"repository"`
	Tag        string `json:"tag"`
	ImageID    string `json:"imageId"`
	Created    string `json:"created"`
	Size       string `json:"size"`
}

type Container struct {
	ContainerID string   `json:"containerId"`
	Image       string   `json:"image"`
	Names       []string `json:"names"`
	Status      string   `json:"status"`
	Ports       string   `json:"ports"`
}
