package main

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/kardianos/service"

	"github.com/zemf4you/autoclaude/internal/config"
)

// The gateway has to come back on its own after a reboot. The systemd of a
// user has no multi-user.target, so a service that hangs on it never starts.
func TestServiceStartsAtLogin(t *testing.T) {
	if service.Platform() != "linux-systemd" {
		t.Skip("systemd is not running")
	}
	// The service goes into a home of its own, and a systemctl that does
	// nothing keeps the test away from the services of the user.
	home, bin := t.TempDir(), t.TempDir()
	t.Setenv("HOME", home)
	t.Setenv("PATH", bin)
	if err := os.WriteFile(filepath.Join(bin, "systemctl"), []byte("#!/bin/sh\necho systemd 259\n"), 0o700); err != nil {
		t.Fatal(err)
	}

	path := filepath.Join(home, ".autoclaude", "config.toml")
	s, err := newSetup(path, &config.Config{}, nil)
	if err != nil {
		t.Fatal(err)
	}
	if err := s.daemon.Install(); err != nil {
		t.Fatal(err)
	}
	content, err := os.ReadFile(filepath.Join(home, ".config", "systemd", "user", "autoclaude.service"))
	if err != nil {
		t.Fatal(err)
	}
	unit := string(content)
	t.Logf("the unit:\n%s", unit)

	if _, install, _ := strings.Cut(unit, "[Install]\n"); install != "WantedBy=default.target\n" {
		t.Errorf("the service starts with %q", install)
	}
	for _, line := range []string{
		` "run" "--config" "` + path + `"`,
		"StandardError=file:" + filepath.Dir(path) + "/autoclaude.err",
		"Restart=always",
	} {
		if !strings.Contains(unit, line+"\n") {
			t.Errorf("the unit has no %q", line)
		}
	}
	if strings.Contains(unit, "{{") {
		t.Error("a part of the template was left as it is")
	}
}
