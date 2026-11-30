package workbench

import (
	"os"
	"path/filepath"
	"testing"
)

func TestSelectConPTYHostKeepsMouseTrackingOnWindows10(t *testing.T) {
	// Windows 10 22H2 is build 19045. Its inbox conhost consumes the mouse
	// modes Claude Code's fullscreen TUI sends, and the wheel never scrolls.
	if got := selectConPTYHost(19045, true); got != conptyHostBundled {
		t.Fatalf("Windows 10 with a bundle used %v", got)
	}
	if got := selectConPTYHost(19041, true); got != conptyHostBundled {
		t.Fatalf("earlier Windows 10 with a bundle used %v", got)
	}
	if got := selectConPTYHost(19045, false); got != conptyHostInbox {
		t.Fatalf("Windows 10 without a bundle used %v", got)
	}
	// Server 2022 and Windows 11 already forward the sequences.
	for _, build := range []uint32{20348, 22000, 26100} {
		if got := selectConPTYHost(build, true); got != conptyHostInbox {
			t.Fatalf("build %d used bundled host %v", build, got)
		}
	}
}

func TestConPTYBundleReadyRequiresBothFiles(t *testing.T) {
	dir := t.TempDir()
	if conptyBundleReady("") || conptyBundleReady(dir) {
		t.Fatal("empty bundle reported ready")
	}
	dll := filepath.Join(dir, "conpty.dll")
	if err := os.WriteFile(dll, []byte("dll"), 0o644); err != nil {
		t.Fatal(err)
	}
	if conptyBundleReady(dir) {
		t.Fatal("DLL without OpenConsole.exe reported ready")
	}
	if err := os.WriteFile(filepath.Join(dir, "OpenConsole.exe"), []byte("host"), 0o644); err != nil {
		t.Fatal(err)
	}
	if !conptyBundleReady(dir) {
		t.Fatal("complete bundle reported missing")
	}
	if err := os.Truncate(dll, 0); err != nil {
		t.Fatal(err)
	}
	if conptyBundleReady(dir) {
		t.Fatal("empty DLL reported ready")
	}
}
