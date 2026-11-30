package workbench

import (
	"os"
	"path/filepath"
)

// inboxConPTYForwardsMouseBuild is the first Windows build whose inbox
// conhost forwards DEC mouse-mode sequences and SGR mouse reports. That
// line starts with Windows Server 2022 (20348). Windows 10, including
// 22H2 build 19045, is older and consumes those sequences inside ConPTY.
const inboxConPTYForwardsMouseBuild = 20348

type conptyHostKind int

const (
	conptyHostInbox conptyHostKind = iota
	conptyHostBundled
)

// selectConPTYHost chooses the pseudoconsole implementation for a terminal.
// A bundled OpenConsole is used only where the inbox host is known to drop
// mouse tracking. Newer inbox hosts already forward it, and stay in use so
// a missing or incompatible bundle cannot change those systems.
func selectConPTYHost(build uint32, bundled bool) conptyHostKind {
	if !bundled || build >= inboxConPTYForwardsMouseBuild {
		return conptyHostInbox
	}
	return conptyHostBundled
}

// conptyBundleReady reports whether dir contains the side-by-side pair the
// DLL requires. OpenConsole.exe has to sit next to conpty.dll; without it
// the DLL silently hosts System32\conhost.exe and mouse tracking is dropped
// again.
func conptyBundleReady(dir string) bool {
	if dir == "" {
		return false
	}
	for _, name := range []string{"conpty.dll", "OpenConsole.exe"} {
		info, err := os.Stat(filepath.Join(dir, name))
		if err != nil || !info.Mode().IsRegular() || info.Size() == 0 {
			return false
		}
	}
	return true
}
