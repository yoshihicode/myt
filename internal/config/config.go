package config

// Config YAML
type Config struct {
	Name      string `yaml:"name"`
	Host      string `yaml:"host"`
	Port      int    `yaml:"port"`
	User      string `yaml:"user"`
	Pass      string `yaml:"password"`
	SSHHost   string `yaml:"ssh_host"`
	SSHPort   int    `yaml:"ssh_port"`
	SSHUser   string `yaml:"ssh_user"`
	SSHPass   string `yaml:"ssh_password"`
	SSHKey    string `yaml:"ssh_key"`
	Charset   string `yaml:"charset"`
	Tee       string `yaml:"tee"`
	ReadWrite bool   `yaml:"read_write"`
}

// KeyBindings maps an action name to the key strings that trigger it, as
// reported by bubbletea's tea.KeyMsg.String() (e.g. "up", "ctrl+e",
// "shift+tab"). Actions left unset keep myt's built-in default binding.
type KeyBindings map[string][]string

// File is the shape of a myt YAML config file: a list of connections plus
// optional keybinding overrides. For backward compatibility, a config file
// containing only a bare list of connections (the pre-keybindings format)
// is also accepted; see main.go for the fallback parsing.
type File struct {
	Connections []Config    `yaml:"connections"`
	Keybindings KeyBindings `yaml:"keybindings"`
}
