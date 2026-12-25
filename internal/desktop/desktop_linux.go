package desktop

import (
	"encoding/json"
	"errors"
	"fmt"
	"io/fs"
	"os"
	"os/exec"
	"path/filepath"
)

// managedSettings is where Claude Desktop reads its settings on Linux. The
// file is system-wide, so writing it takes sudo.
const managedSettings = "/etc/claude-desktop/managed-settings.json"

// nssDirectory holds the per-user certificate store that Chromium reads.
func nssDirectory() string {
	home, _ := os.UserHomeDir()
	return filepath.Join(home, ".pki", "nssdb")
}

func nssDatabase() string {
	return "sql:" + nssDirectory()
}

func trusted(ca authority) bool {
	return succeeds("certutil", "-d", nssDatabase(), "-L", "-n", ca.name)
}

func trust(ca authority) error {
	if _, err := exec.LookPath("certutil"); err != nil {
		return errors.New("the `certutil` command is missing: " + certutilAdvice())
	}
	if err := createDatabase(); err != nil {
		return err
	}
	return run("certutil", "-d", nssDatabase(), "-A", "-t", "C,,", "-n", ca.name, "-i", ca.path)
}

// certutilPackages names the package with certutil for each package manager;
// few distributions install it by default.
var certutilPackages = []struct{ manager, install string }{
	{"apt-get", "sudo apt install libnss3-tools"},
	{"dnf", "sudo dnf install nss-tools"},
	{"pacman", "sudo pacman -S nss"},
	{"zypper", "sudo zypper install mozilla-nss-tools"},
}

func certutilAdvice() string {
	for _, p := range certutilPackages {
		if _, err := exec.LookPath(p.manager); err == nil {
			return "install it with `" + p.install + "`"
		}
	}
	return "install the NSS tools of your distribution"
}

// createDatabase creates the certificate store where no Chromium browser has
// done so yet; certutil does not add to a store that is not there.
func createDatabase() error {
	if _, err := os.Stat(filepath.Join(nssDirectory(), "cert9.db")); !errors.Is(err, fs.ErrNotExist) {
		return err
	}
	if err := os.MkdirAll(nssDirectory(), 0o700); err != nil {
		return err
	}
	return run("certutil", "-d", nssDatabase(), "-N", "--empty-password")
}

func untrust(ca authority) error {
	return run("certutil", "-d", nssDatabase(), "-D", "-n", ca.name)
}

func proxyInstalled() bool {
	data, _ := os.ReadFile(managedSettings)
	settings := map[string]any{}
	json.Unmarshal(data, &settings)
	_, set := settings[proxySetting]
	return set
}

func setProxy(pacURL string) error {
	return writeSettings(func(settings map[string]any) { settings[proxySetting] = pacURL })
}

func unsetProxy() error {
	return writeSettings(func(settings map[string]any) { delete(settings, proxySetting) })
}

// writeSettings applies change to the managed settings, keeping every other
// setting the file holds.
func writeSettings(change func(map[string]any)) error {
	settings := map[string]any{}
	data, err := os.ReadFile(managedSettings)
	switch {
	case errors.Is(err, fs.ErrNotExist):
	case err != nil:
		return err
	default:
		if err := json.Unmarshal(data, &settings); err != nil {
			return fmt.Errorf("%s: %w", managedSettings, err)
		}
	}
	change(settings)
	if len(settings) == 0 {
		if errors.Is(err, fs.ErrNotExist) {
			return nil
		}
		return run("sudo", "rm", managedSettings)
	}
	file, err := os.CreateTemp("", "autoclaude-*.json")
	if err != nil {
		return err
	}
	defer os.Remove(file.Name())
	encoder := json.NewEncoder(file)
	encoder.SetIndent("", "  ")
	if err := encoder.Encode(settings); err != nil {
		return err
	}
	if err := file.Close(); err != nil {
		return err
	}
	return run("sudo", "install", "-D", "-m", "644", file.Name(), managedSettings)
}

func launch(flag string) error {
	return run("claude-desktop", flag)
}

// byHandSteps is empty: nothing here is left to the user.
var byHandSteps []string
