package main

import (
	"flag"
	"log"
	"os"

	tea "github.com/charmbracelet/bubbletea"
	_ "github.com/go-sql-driver/mysql"
	"gopkg.in/yaml.v3"

	"myt/internal/config"
	"myt/internal/core"
)

func main() {
	confPath := flag.String("conf", "", "Path to YAML config file (e.g., myt.yaml)")

	host := flag.String("host", "", "MySQL host address")
	port := flag.Int("port", 3306, "MySQL port")
	user := flag.String("user", "", "MySQL username")
	pass := flag.String("password", "", "MySQL password")

	rw := flag.Bool("rw", false, "Enable read-write mode (Caution: Allows DML with autocommit=0)")
	charset := flag.String("charset", "utf8mb4", "Character set for the connection")
	tee := flag.String("tee", "", "Output file path for query results (Appends results)")

	sshHost := flag.String("ssh-host", "", "SSH bastion host address (e.g., 192.168.1.10)")
	sshPort := flag.Int("ssh-port", 22, "SSH port")
	sshUser := flag.String("ssh-user", "", "SSH username")
	sshPass := flag.String("ssh-password", "", "SSH password")
	sshKey := flag.String("ssh-key", "", "Path to SSH private key (e.g., ~/.ssh/id_rsa)")
	flag.Parse()

	var configs []config.Config
	var keyBindings config.KeyBindings

	if *confPath != "" {
		data, err := os.ReadFile(*confPath)
		if err != nil {
			log.Fatalf("Failed to load the configuration file: %v", err)
		}

		var file config.File
		if err := yaml.Unmarshal(data, &file); err == nil && len(file.Connections) > 0 {
			// New format: a `connections:` list plus optional `keybindings:`.
			configs = file.Connections
			keyBindings = file.Keybindings
		} else if err := yaml.Unmarshal(data, &configs); err != nil {
			// Legacy format: the file is just a bare list of connections.
			log.Fatalf("Failed to parse YAML: %v", err)
		}

		for i := range configs {
			if configs[i].Port == 0 {
				configs[i].Port = 3306
			}
			if configs[i].SSHHost != "" && configs[i].SSHPort == 0 {
				configs[i].SSHPort = 22
			}
			if configs[i].Charset == "" {
				configs[i].Charset = *charset
			}
			if configs[i].Tee == "" {
				configs[i].Tee = *tee
			}
			if configs[i].ReadWrite == false {
				configs[i].ReadWrite = *rw
			}
		}
	} else {

		configs = append(configs, config.Config{
			Name:      "CLI Connection",
			Host:      *host,
			Port:      *port,
			User:      *user,
			Pass:      *pass,
			Charset:   *charset,
			Tee:       *tee,
			SSHHost:   *sshHost,
			SSHPort:   *sshPort,
			SSHUser:   *sshUser,
			SSHPass:   *sshPass,
			SSHKey:    *sshKey,
			ReadWrite: *rw,
		})
	}

	m := core.NewModel(configs, *confPath != "", keyBindings)
	defer func() {
		m.Close()
	}()
	if len(m.ErrorMsg) != 0 {
		log.Fatalf("Application error: %v", m.ErrorMsg)
	}

	p := tea.NewProgram(m)
	if _, err := p.Run(); err != nil {
		log.Fatalf("Application error: %v", err)
	}
}
