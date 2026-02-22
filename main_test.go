// main_test.go
package main

import (
	"runtime"
	"strings"
	"testing"
)

func TestNormalizeAndValidateInput(t *testing.T) {
	tests := []struct {
		name      string
		inputType string
		value     string
		want      string
		isValid   bool
	}{
		{"Valid Domain", "domain", "google.com", "google.com", true},
		{"Invalid Domain", "domain", "not_a_domain", "", false},
		{"Valid IP", "ip", "1.1.1.1", "1.1.1.1", true},
		{"Invalid IP", "ip", "256.256.256.256", "", false},
		{"Valid URL no scheme", "url", "example.com", "https://example.com", true},
		{"Valid URL with scheme", "url", "http://test.com", "http://test.com", true},
		{"Invalid URL", "url", "   ", "", false},
		{"Valid Port", "port", "8080", "8080", true},
		{"Invalid Port Range", "port", "70000", "", false},
		{"Valid Email", "email", "test@target.com", "test@target.com", true},
		{"Empty Input", "domain", "", "", false},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, valid, _ := normalizeAndValidateInput(tt.inputType, tt.value)
			if valid != tt.isValid {
				t.Errorf("normalizeAndValidateInput() valid = %v, want %v", valid, tt.isValid)
			}
			if valid && got != tt.want {
				t.Errorf("normalizeAndValidateInput() got = %v, want %v", got, tt.want)
			}
		})
	}
}

func TestEscapeShellArg(t *testing.T) {
	tests := []struct {
		name string
		arg  string
	}{
		{"Normal", "example.com"},
		{"With spaces", "hello world"},
		{"With single quote", "it's"},
		{"With double quote", `say "hello"`},
		{"With special chars", "a&b|c(d)e$f"},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			escaped := escapeShellArg(tt.arg)
			// Pastikan string hasil diawali dan diakhiri dengan kutip yang sesuai
			if runtime.GOOS == "windows" {
				if !strings.HasPrefix(escaped, `"`) || !strings.HasSuffix(escaped, `"`) {
					t.Errorf("Windows escape should wrap with double quotes: %s", escaped)
				}
				// Pastikan petik dua di dalam digandakan
				if strings.Contains(escaped, `"`) && escaped != `"`+strings.ReplaceAll(tt.arg, `"`, `""`)+`"` {
					t.Errorf("Windows escape did not double inner quotes correctly: %s", escaped)
				}
			} else {
				if !strings.HasPrefix(escaped, `'`) || !strings.HasSuffix(escaped, `'`) {
					t.Errorf("Unix escape should wrap with single quotes: %s", escaped)
				}
				// Pastikan tidak ada kutip tunggal di dalam tanpa escape
				if strings.Contains(escaped, `'`) && escaped != `'`+strings.ReplaceAll(tt.arg, `'`, `'\''`)+`'` {
					t.Errorf("Unix escape did not escape inner single quotes correctly: %s", escaped)
				}
			}
		})
	}
}

func TestGetSmartInstallCmd(t *testing.T) {
	tool := Tool{Name: "Test", Install: "apt install nmap"}
	cmd := getSmartInstallCmd(tool)

	if cmd == "" {
		t.Errorf("getSmartInstallCmd() returned empty string for valid install command")
	}

	// Cek apakah mengandung keyword kunci sesuai platform
	if runtime.GOOS == "windows" {
		if !strings.Contains(cmd, "choco") && !strings.Contains(cmd, "scoop") {
			t.Errorf("getSmartInstallCmd() on Windows should contain choco or scoop, got: %s", cmd)
		}
	} else {
		if !strings.Contains(cmd, "apt-get") && !strings.Contains(cmd, "dnf") && !strings.Contains(cmd, "pacman") && !strings.Contains(cmd, "snap") {
			t.Errorf("getSmartInstallCmd() on Linux should contain package manager, got: %s", cmd)
		}
	}
}

func TestDropLastRune(t *testing.T) {
	tests := []struct {
		input string
		want  string
	}{
		{"hello", "hell"},
		{"世界", "世"},
		{"A", ""},
		{"", ""},
	}

	for _, tt := range tests {
		if got := dropLastRune(tt.input); got != tt.want {
			t.Errorf("dropLastRune(%q) = %q, want %q", tt.input, got, tt.want)
		}
	}
}
