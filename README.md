# MySQL/MariaDB Tiny Tui Client (`myt`)
![myt](screenshot.gif)  
`myt` is terminal based MySQL/MariaDB client.

## ⚙️ Features
* **🛡️ Safety First:** Default Read-Only mode and enforced `autocommit=0` in Read-Write mode to protect your data. 
* **🔒 Built-in SSH Tunneling:** Easily connect to remote databases through secure bastion hosts using passwords or SSH private keys.
* **🤖 Auto-Completion:** Case-insensitive autocomplete for standard SQL keywords, table names, and columns.
* **📂 Multi-Format Rendering:** View or seamlessly log results to a file in **GRID, MARKDOWN, CSV, or JSON** formats.
* **🧩 No Dependencies:** Just a single binary with zero external runtime requirements.
* **🖥️ Cross-Platform:** Available for Windows, macOS, and Linux.

## 💾 Download
Download prebuilt binaries from the latest release:  
👉 [Get the latest binaries](https://github.com/yoshihicode/myt/releases/latest)

## 📦 Installation
### 🐧 Linux
```bash
wget https://github.com/yoshihicode/myt/releases/latest/download/myt_linux_amd64.tar.gz
tar -xzvf myt_linux_amd64.tar.gz
sudo mv myt /usr/local/bin/

# Run
myt -host=127.0.0.1 -port=3306 -user=root -password=your_password
```

### 🍎🍺 macOS / Homebrew
```bash
brew tap yoshihicode/tap
brew install myt

# Run
myt -host=127.0.0.1 -port=3306 -user=root -password=your_password
```

### 🪟 Windows
```powershell
Invoke-WebRequest -OutFile myt_windows_amd64.tar.gz https://github.com/yoshihicode/myt/releases/latest/download/myt_windows_amd64.tar.gz
tar -xzvf myt_windows_amd64.tar.gz

# Run
.\myt.exe -host=127.0.0.1 -port=3306 -user=root -passwordyour_password
```

## 🚀 Quick start
💡 **Security Tip:** For both CLI flags and Configuration files, you can omit the `-password` or `-ssh-password` fields. `myt` will securely prompt you for them at startup with masked input.

### Direct Connection
```bash
myt -host=127.0.0.1 -port=3306 -user=root -password=your_password
```

### SSH Connection
⚠️ **Prerequisite for SSH Tunneling:** `myt` verifies the bastion host's SSH key against your local `~/.ssh/known_hosts` and refuses to connect if the key is missing or doesn't match (to protect against man-in-the-middle attacks). Before using `-ssh-host`, register the bastion's key by connecting to it once with the standard `ssh` command (accepting the fingerprint prompt), or by running:
```bash
ssh-keyscan -p <ssh-port> <ssh-host> >> ~/.ssh/known_hosts
```
Note that this must match the exact hostname/IP you pass to `myt` — e.g. entries for `localhost` will not be used for `127.0.0.1`, since they are matched as literal strings, not resolved. If the bastion's host key changes (e.g. a recreated container or reinstalled server), remove the stale entry first with `ssh-keygen -R "[host]:port"` before re-scanning.

#### SSH Tunnel (Password Authentication)
```bash
myt -host=10.0.0.5 -user=db_user -password=db_password -ssh-host=192.168.1.10 -ssh-port=22 -ssh-user=bastion_user -ssh-password=bastion_password
```
#### SSH Tunnel (SSH Key Authentication)
```bash
myt -host=10.0.0.5 -user=db_user -password=db_password -ssh-host=192.168.1.10 -ssh-user=bastion_user -ssh-key=$HOME/.ssh/id_rsa
```
### Configuration File

Manage multiple database environments easily by utilizing a configuration file. You can define various environments (e.g., local, staging, production) and launch `myt` with the `-conf` flag.

```bash
myt -conf myt.yaml
```
#### Fields
|Field|Type|Description|Default|Note|
| --- | --- | --- | --- | --- |
| name | string | Required. A unique name for this connection configuration. || Used as the dynamic network name. |
| host | string | MySQL server host address. |||
| port | int | MySQL server port number.| 3306 ||
| user | string | MySQL username. |||
| password | string | MySQL password. || Leave empty to enter password securely via TUI. |
| charset| string | Character set for the MySQL connection. | utf8mb4 ||
| tee | string | Output file path for query results (appended), mimicking the MySQL `tee` command. |||
| ssh_host| string | SSH bastion host address for tunneling. |||
| ssh_port| int | SSH bastion server port number. | 22 ||
| ssh_user| string | SSH username for the bastion server. |||
| ssh_password| string | SSH password for the bastion server. || Leave empty to enter password securely via TUI. Used if ssh_key is empty. |
| ssh_key| string | Path to your SSH private key. || e.g. /home/user/.ssh/id_rsa |
| read_write| bool | Enable read-write mode  | false | Allows DML with autocommit=0 |

#### Yaml
```yml
- name: production-db
  host: 10.0.0.5
  port: 3306
  user: root
  password: prod_secret_password
  charset: utf8mb4
  ssh_host: 192.168.1.10
  ssh_port: 22
  ssh_user: ubuntu
  ssh_key: /home/user/.ssh/id_rsa

- name: staging-db
  host: 127.0.0.1
  port: 3306
  user: root
  password: local_password
  tee:  sql.logs
  read_write: true
```
see [sample.yml](sample.yml)  

#### Custom Key Bindings

You can override myt's default keybindings from the config file. To do so, wrap your connections in a `connections:` list and add a `keybindings:` section (the bare list format shown above still works as-is if you don't need custom keybindings):

```yml
keybindings:
  quit: ["ctrl+q"]       # replaces the default ctrl+c
  help: ["?", "ctrl+h"]  # multiple keys can trigger the same action

connections:
  - name: production-db
    host: 10.0.0.5
    port: 3306
    user: root
    password: prod_secret_password
```

Only the actions you list are overridden; anything you omit keeps its default. Key names are whatever [bubbletea](https://github.com/charmbracelet/bubbletea) reports for the key press, e.g. `a`, `enter`, `esc`, `tab`, `shift+tab`, `ctrl+e`, `ctrl+shift+r`.

| Action | Default key(s) | Behavior |
| --- | --- | --- |
| `quit` | `ctrl+c` | Exit the application |
| `help` | `ctrl+h` | Toggle the help overlay |
| `clear_screen` | `ctrl+l` | Clear the result screen (and scrollback, where supported) |
| `cursor_up` | `up` | Move the panel cursor up |
| `cursor_down` | `down` | Move the panel cursor down |
| `confirm` | `enter` | Connect / select / submit / insert into the SQL editor |
| `back` | `esc` | Go back, cancel, or disconnect, depending on the screen |
| `focus_next` | `tab` | Focus the next panel |
| `focus_prev` | `shift+tab` | Focus the previous panel |
| `format_cycle` | `ctrl+f` | Cycle the output format (GRID → MARKDOWN → CSV → JSON) |
| `run_query` | `ctrl+e` | Execute the written SQL |
| `clear_editor` | `ctrl+u` | Clear the SQL editor |
| `reload` | `ctrl+r` | Reload metadata/schema from the current database |
| `autocomplete` | `ctrl+space`, `ctrl+@`, `ctrl+n` | Trigger/cycle autocomplete in the SQL editor |
| `confirm_yes` | `y`, `Y` | Confirm "Yes" on a confirmation prompt |
| `confirm_no` | `n`, `N` | Confirm "No" on a confirmation prompt (`back`'s key also works here) |

The help overlay (`Ctrl+H` by default) and the on-screen footers always reflect your configured keys, so there's nothing else to keep in sync.

## 📘 Usage
```
Usage of myt:
  -charset string
        Character set for the connection (default "utf8mb4")
  -conf string
        Path to YAML config file (e.g., myt.yaml)
  -host string
        MySQL host address
  -password string
        MySQL password
  -port int
        MySQL port (default 3306)
  -rw
        Enable read-write mode (Caution: Allows DML with autocommit=0)
  -ssh-host string
        SSH bastion host address (e.g., 192.168.1.10)
  -ssh-key string
        Path to SSH private key (e.g., ~/.ssh/id_rsa)
  -ssh-password string
        SSH password
  -ssh-port int
        SSH port (default 22)
  -ssh-user string
        SSH username
  -tee string
        Output file path for query results (Appends results)
  -user string
        MySQL username
```

## ⌨ Key Bindings
### Global Shortcuts
| Key | Action |
| --- | --- |
| Tab | Focus next panel |
| Shift + Tab | Focus previous Panel |
| ESC | Back to previous screen |
| Ctrl+L | Clear terminal result screen |
| Ctrl+R | Reload metadata/schema from the current database |
| Ctrl+C | Exit Application |
| Ctrl+H | Toggle Help window |
| Esc | Disconnect and return to the connection selection page (only when started with a configuration file) |

### Schema Panels
| Key | Action |
| --- | --- |
|↑ / ↓ | Move the panel cursor up and down |
|Enter | Select item / Insert the highlighted name directly into the SQL editor |
|Letter / Digit | Jump the cursor to the next item starting with that character (press repeatedly to cycle through matches) |

### SQL Panel
| Key | Action |
| --- | --- |
| Ctrl+N or [Ctrl+Space] | Trigger autocomplete / cycle through candidate matches |
| Ctrl+F | Switch output formats cyclically (GRID ➔ MARKDOWN ➔ CSV ➔ JSON) |
| Ctrl+E | Execute the written SQL query (supports multi-queries separated by `;`) |
| Ctrl+U | Clear all text inside the SQL editor |

