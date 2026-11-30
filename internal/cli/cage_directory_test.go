package cli

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/Lee-xeo/Claude-Cage/internal/cage"
	"github.com/Lee-xeo/Claude-Cage/internal/vmname"
)

// Terminal multiplexers display the foreground process directory. Cage names
// its one environment without moving that process out of the launch directory.
func TestCageProjectDirKeepsTheLaunchDirectory(t *testing.T) {
	profile := t.TempDir()
	project := t.TempDir()
	if err := os.WriteFile(filepath.Join(profile, "config.json"), []byte("{}\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	envDir := cage.EnvironmentDir(profile)
	if err := os.MkdirAll(envDir, 0o700); err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = os.RemoveAll(envDir) })
	t.Chdir(project)
	t.Setenv(cage.ConfigEnv, filepath.Join(profile, "config.json"))
	t.Setenv("AGENT_VM_STATE_DIR", filepath.Join(profile, "state"))

	e, err := newApp(IO{})
	if err != nil {
		t.Fatal(err)
	}
	got, err := e.projectDir("")
	if err != nil {
		t.Fatal(err)
	}
	want, err := vmname.AbsDir(envDir)
	if err != nil {
		t.Fatal(err)
	}
	if got != want {
		t.Fatalf("environment directory = %q, want %q", got, want)
	}
	if cage.InstanceName(profile, got) != cage.InstanceName(profile, envDir) {
		t.Fatalf("VM name %q from %q, environment name %q from %q", cage.InstanceName(profile, got), got, cage.InstanceName(profile, envDir), envDir)
	}
	wd, err := os.Getwd()
	if err != nil {
		t.Fatal(err)
	}
	if !sameDir(wd, project) {
		t.Fatalf("process directory = %q, launch directory = %q", wd, project)
	}

	other := t.TempDir()
	explicit, err := e.projectDir(other)
	if err != nil {
		t.Fatal(err)
	}
	otherAbs, err := vmname.AbsDir(other)
	if err != nil || explicit != otherAbs {
		t.Fatalf("explicit directory = %q, want %q (%v)", explicit, otherAbs, err)
	}

	var stdout, stderr strings.Builder
	if code := e.nameCmd(nil, IO{Stdout: &stdout, Stderr: &stderr}); code != 0 || stdout.String() != e.instanceName(got)+"\n" || stderr.Len() != 0 {
		t.Fatalf("name = %d %q %q", code, stdout.String(), stderr.String())
	}
	if wd, err = os.Getwd(); err != nil || !sameDir(wd, project) {
		t.Fatalf("name moved the process to %q (%v)", wd, err)
	}
}

func TestProjectDirWithoutCageUsesTheProcessDirectory(t *testing.T) {
	project := t.TempDir()
	t.Chdir(project)
	t.Setenv("AGENT_VM_STATE_DIR", filepath.Join(t.TempDir(), "state"))
	t.Setenv(cage.ConfigEnv, "")
	e, err := newApp(IO{})
	if err != nil {
		t.Fatal(err)
	}
	got, err := e.projectDir("")
	if err != nil {
		t.Fatal(err)
	}
	want, err := vmname.AbsDir("")
	if err != nil || got != want || e.cageProfile != "" {
		t.Fatalf("directory = %q, want %q, profile %q (%v)", got, want, e.cageProfile, err)
	}
}
