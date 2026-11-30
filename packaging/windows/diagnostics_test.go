package windows_test

import (
	"os"
	"strings"
	"testing"
)

func TestSilentInstallerRecordsUnpackAndUninstallerSeparately(t *testing.T) {
	source, err := os.ReadFile("Cage.nsi")
	if err != nil {
		t.Fatal(err)
	}
	text := string(source)
	unpack := strings.Index(text, `StrCpy $HelperExit "unpack_files:$0"`)
	uninstaller := strings.Index(text, `StrCpy $HelperExit "write_uninstaller:$0"`)
	if unpack < 0 || uninstaller < 0 || unpack > uninstaller {
		t.Fatal("payload extraction and WriteUninstaller must fail as separate diagnostic steps")
	}
	between := text[unpack:uninstaller]
	if !strings.Contains(between, "WriteUninstaller") || strings.Contains(between, `File /r`) {
		t.Fatal("the uninstaller check must follow WriteUninstaller and not another payload copy")
	}
	if !strings.Contains(text, `StrCpy $4 "$TEMP\Cage-setup-diagnostics.json"`) {
		t.Fatal("silent setup without /DIAGNOSTICS= does not write a diagnostic file")
	}
	if !strings.Contains(text, `StrCpy $HelperExit "unsupported_architecture"`) || !strings.Contains(text, `StrCpy $HelperExit "unsupported_windows"`) {
		t.Fatal("early silent rejection does not record why setup stopped")
	}
}
