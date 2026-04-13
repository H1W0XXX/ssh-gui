package model

type FileEntry struct {
	Name         string `json:"name"`
	Path         string `json:"path"`
	IsDir        bool   `json:"isDir"`
	Size         int64  `json:"size"`
	ModifiedUnix int64  `json:"modifiedUnix"`
	Mode         string `json:"mode"`
}

type DirectoryListing struct {
	HostID  string      `json:"hostId"`
	Path    string      `json:"path"`
	Entries []FileEntry `json:"entries"`
}

type FileContent struct {
	HostID  string `json:"hostId"`
	Path    string `json:"path"`
	Content string `json:"content"`
}
