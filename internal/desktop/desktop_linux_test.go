package desktop

import (
	"os/exec"
	"path/filepath"
	"strings"
	"testing"

	"github.com/zemf4you/autoclaude/internal/proxy"
)

func TestTrustWithoutCertutil(t *testing.T) {
	t.Setenv("HOME", t.TempDir())
	t.Setenv("PATH", t.TempDir())
	err := trust(authority{name: "Test CA", path: "ca.pem"})
	if err == nil || !strings.Contains(err.Error(), "`certutil` command is missing") {
		t.Fatalf("trust without certutil: %v", err)
	}
}

// A new account has no certificate store until a Chromium browser has run.
func TestTrustCreatesTheDatabase(t *testing.T) {
	if _, err := exec.LookPath("certutil"); err != nil {
		t.Skip("certutil is not installed")
	}
	t.Setenv("HOME", t.TempDir())
	dir := t.TempDir()
	if _, _, err := proxy.LoadCA(dir, "ca", "claude.ai"); err != nil {
		t.Fatal(err)
	}
	ca, err := readAuthority(filepath.Join(dir, "ca.pem"))
	if err != nil {
		t.Fatal(err)
	}
	if trusted(ca) {
		t.Fatal("trusted before trust")
	}
	if err := trust(ca); err != nil {
		t.Fatal(err)
	}
	if !trusted(ca) {
		t.Fatal("not trusted after trust")
	}
	if err := untrust(ca); err != nil {
		t.Fatal(err)
	}
	if trusted(ca) {
		t.Fatal("trusted after untrust")
	}
}
