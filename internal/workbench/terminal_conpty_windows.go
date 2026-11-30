package workbench

import (
	"os"
	"path/filepath"
	"sync"
	"syscall"
	"unsafe"

	"github.com/Lee-xeo/Claude-Cage/internal/diagnostics"
	"golang.org/x/sys/windows"
)

// conptyHost is one pseudoconsole implementation. Create, resize and close
// must all come from the same module: a handle from conpty.dll is not a
// kernel32 pseudoconsole.
type conptyHost struct {
	bundled bool
	create  func(size windows.Coord, in, out windows.Handle, flags uint32) (windows.Handle, error)
	resize  func(console windows.Handle, size windows.Coord) error
	close   func(console windows.Handle)
}

func inboxConPTYHost() conptyHost {
	return conptyHost{
		create: func(size windows.Coord, in, out windows.Handle, flags uint32) (windows.Handle, error) {
			var console windows.Handle
			err := windows.CreatePseudoConsole(size, in, out, flags, &console)
			return console, err
		},
		resize: windows.ResizePseudoConsole,
		close:  windows.ClosePseudoConsole,
	}
}

type conptyDLL struct {
	create, resize, close uintptr
}

func (d conptyDLL) host() conptyHost {
	return conptyHost{
		bundled: true,
		create: func(size windows.Coord, in, out windows.Handle, flags uint32) (windows.Handle, error) {
			var console windows.Handle
			packed := *(*uint32)(unsafe.Pointer(&size))
			r0, _, _ := syscall.SyscallN(d.create, uintptr(packed), uintptr(in), uintptr(out), uintptr(flags), uintptr(unsafe.Pointer(&console)))
			if r0 != 0 {
				return 0, syscall.Errno(r0)
			}
			return console, nil
		},
		resize: func(console windows.Handle, size windows.Coord) error {
			packed := *(*uint32)(unsafe.Pointer(&size))
			r0, _, _ := syscall.SyscallN(d.resize, uintptr(console), uintptr(packed))
			if r0 != 0 {
				return syscall.Errno(r0)
			}
			return nil
		},
		close: func(console windows.Handle) {
			_, _, _ = syscall.SyscallN(d.close, uintptr(console))
		},
	}
}

func loadBundledConPTY(dir string) (conptyHost, error) {
	handle, err := windows.LoadLibraryEx(filepath.Join(dir, "conpty.dll"), 0, windows.LOAD_LIBRARY_SEARCH_DLL_LOAD_DIR|windows.LOAD_LIBRARY_SEARCH_SYSTEM32)
	if err != nil {
		return conptyHost{}, err
	}
	var loaded conptyDLL
	for _, proc := range []struct {
		name string
		slot *uintptr
	}{
		{"CreatePseudoConsole", &loaded.create},
		{"ResizePseudoConsole", &loaded.resize},
		{"ClosePseudoConsole", &loaded.close},
	} {
		addr, procErr := windows.GetProcAddress(handle, proc.name)
		if procErr != nil {
			_ = windows.FreeLibrary(handle)
			return conptyHost{}, procErr
		}
		*proc.slot = addr
	}
	return loaded.host(), nil
}

func bundledConPTYDir() string {
	exe, err := os.Executable()
	if err != nil {
		return ""
	}
	return filepath.Join(filepath.Dir(exe), "runtime", "conpty")
}

var (
	conptyOnce     sync.Once
	conptySelected conptyHost
	conptyFallback sync.Once
)

func conptyForTerminal() conptyHost {
	conptyOnce.Do(func() {
		conptySelected = inboxConPTYHost()
		build := windows.RtlGetVersion().BuildNumber
		dir := bundledConPTYDir()
		ready := conptyBundleReady(dir)
		if build < inboxConPTYForwardsMouseBuild && !ready {
			diagnostics.Log("warn", "terminal", "Windows 10 fullscreen mouse tracking needs runtime/conpty beside cage.exe")
		}
		if selectConPTYHost(build, ready) != conptyHostBundled {
			return
		}
		loaded, err := loadBundledConPTY(dir)
		if err != nil {
			diagnostics.Log("warn", "terminal", "Windows 10 mouse tracking stays on the inbox console host: "+err.Error())
			return
		}
		conptySelected = loaded
	})
	return conptySelected
}

func createPseudoConsole(host conptyHost, size windows.Coord, in, out windows.Handle) (windows.Handle, conptyHost, error) {
	console, err := host.create(size, in, out, 0)
	if err == nil || !host.bundled {
		return console, host, err
	}
	conptyFallback.Do(func() {
		diagnostics.Log("warn", "terminal", "bundled console host failed; using the inbox host: "+err.Error())
	})
	inbox := inboxConPTYHost()
	console, err = inbox.create(size, in, out, 0)
	return console, inbox, err
}
