package config

func Defaults() Config {
	return Config{
		Server: ServerConfig{
			Listen:      "127.0.0.1:8930",
			OpenBrowser: false,
		},
		Paths: PathsConfig{
			HostsFile:  "hosts.yaml",
			WebDir:     "embedded",
			ScriptsDir: "scripts/remote",
		},
		UI: UIConfig{
			Title:           "SSH GUI",
			DefaultLanguage: "zh-CN",
			DefaultTheme:    "light",
		},
	}
}
