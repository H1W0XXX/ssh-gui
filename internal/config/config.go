package config

type Config struct {
	Server ServerConfig `yaml:"server"`
	Paths  PathsConfig  `yaml:"paths"`
	UI     UIConfig     `yaml:"ui"`
}

type ServerConfig struct {
	Listen      string `yaml:"listen"`
	OpenBrowser bool   `yaml:"open_browser"`
}

type PathsConfig struct {
	HostsFile  string `yaml:"hosts_file"`
	WebDir     string `yaml:"web_dir"`
	ScriptsDir string `yaml:"scripts_dir"`
}

type UIConfig struct {
	Title           string `yaml:"title"`
	DefaultLanguage string `yaml:"default_language"`
	DefaultTheme    string `yaml:"default_theme"`
}
