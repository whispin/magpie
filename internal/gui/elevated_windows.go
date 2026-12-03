//go:build windows && !nogui

package gui

import (
	"errors"
	"log"
	"os"
	"strings"
	"unsafe"

	"github.com/yetone/magpie/internal/settings"
	"golang.org/x/sys/windows"
)

// stopBesideElevated ends a launch while the magpie running on this
// config runs as administrator, saying so in a box first. Wails would
// hand the launch to that magpie in a WM_COPYDATA that Windows drops on
// the way up to an elevated window (UIPI), and then quit: a double-click
// showed nothing while "Run as administrator" opened the window (柒拾 on
// Discord). It comes before anything else starts, so a download opened
// from the Desktop doesn't open the installed copy only to have that one
// say it too. Anything that can't be told runs on as before.
func stopBesideElevated() bool {
	pid, ok := elevatedInstance(instanceID())
	if !ok {
		return false
	}
	log.Printf("magpie: the magpie running on this config (pid %d) runs as administrator, and Windows keeps this launch from reaching it; quit it from its tray icon, then open magpie again", pid)
	if why := unanswerable(os.Getenv("CI"), visibleDesktop()); why != "" {
		return true
	}
	title, body := elevatedNotice(trayLang(settings.Shared().Lang, systemLang))
	elevatedBox(title, body)
	return true
}

// elevatedBox is Windows' own message box, with OK only.
var elevatedBox = func(title, body string) {
	const mbIconWarning = 0x30
	procMessageBoxW.Call(0,
		uintptr(unsafe.Pointer(windows.StringToUTF16Ptr(body))),
		uintptr(unsafe.Pointer(windows.StringToUTF16Ptr(title))),
		mbIconWarning|mbSetForeground|mbTopmost)
}

// elevatedInstance says whether the magpie holding the single instance
// id runs at a higher integrity level than this process (elevated, where
// this one isn't), and its pid. That magpie is found by the hidden window
// Wails makes for a second launch to reach it.
func elevatedInstance(id string) (int, bool) {
	class, name := instanceWindow(id)
	hwnd, _, _ := procFindWindowW.Call(
		uintptr(unsafe.Pointer(windows.StringToUTF16Ptr(class))),
		uintptr(unsafe.Pointer(windows.StringToUTF16Ptr(name))))
	if hwnd == 0 {
		return 0, false
	}
	var pid uint32
	procGetWindowThreadProcessId.Call(hwnd, uintptr(unsafe.Pointer(&pid)))
	if pid == 0 || int(pid) == os.Getpid() {
		return 0, false
	}
	mine, err := integrity(windows.GetCurrentProcessToken())
	if err != nil {
		return 0, false
	}
	p, err := windows.OpenProcess(windows.PROCESS_QUERY_LIMITED_INFORMATION, false, pid)
	if err != nil {
		return 0, false
	}
	defer windows.CloseHandle(p)
	var t windows.Token
	if err := windows.OpenProcessToken(p, windows.TOKEN_QUERY, &t); err != nil {
		return 0, false
	}
	defer t.Close()
	theirs, err := integrity(t)
	if err != nil {
		return 0, false
	}
	return int(pid), theirs > mine
}

// integrity is a token's integrity level, its label's last RID
// (SECURITY_MANDATORY_MEDIUM_RID, _HIGH_RID …).
func integrity(t windows.Token) (uint32, error) {
	var n uint32
	err := windows.GetTokenInformation(t, windows.TokenIntegrityLevel, nil, 0, &n)
	if n == 0 {
		return 0, err
	}
	b := make([]byte, n)
	if err := windows.GetTokenInformation(t, windows.TokenIntegrityLevel, &b[0], n, &n); err != nil {
		return 0, err
	}
	sid := (*windows.Tokenmandatorylabel)(unsafe.Pointer(&b[0])).Label.Sid
	c := sid.SubAuthorityCount()
	if c == 0 {
		return 0, errors.New("an integrity label with no RID")
	}
	return sid.SubAuthority(uint32(c - 1)), nil
}

// instanceWindow is the class and name of the hidden window Wails makes
// for the single instance (its single_instance_windows.go).
func instanceWindow(id string) (class, name string) {
	return "wails-app-" + id + "-sic", "wails-app-" + id + "-siw"
}

// unanswerable says why the notice would go unanswered, "" when someone
// can answer it: ci is the CI variable every CI service sets (GitHub's,
// GitLab's, Azure's: true or 1), visible whether the desktop is one a
// person sees (visibleDesktop). The install-folder dialog this came with
// is removed from this build; the notice beside an elevated magpie keeps
// the same guard.
func unanswerable(ci string, visible bool) string {
	switch strings.ToLower(strings.TrimSpace(ci)) {
	case "", "0", "false", "no":
	default:
		return "CI=" + ci
	}
	if !visible {
		return "no one sees this desktop"
	}
	return ""
}

// visibleDesktop says whether this process's window station is one a
// person sees (WSF_VISIBLE): not a service's, nor an SSH session's. True
// when it can't be told, so the notice is shown as before.
func visibleDesktop() bool {
	ws, _, _ := procGetWinStation.Call()
	if ws == 0 {
		return true
	}
	// USEROBJECTFLAGS: fInherit, fReserved (BOOLs), dwFlags
	var flags struct{ inherit, reserved, flags uint32 }
	var n uint32
	const uoiFlags, wsfVisible = 1, 1
	ok, _, _ := procGetUserObjInfo.Call(ws, uoiFlags, uintptr(unsafe.Pointer(&flags)), unsafe.Sizeof(flags), uintptr(unsafe.Pointer(&n)))
	if ok == 0 {
		return true
	}
	return flags.flags&wsfVisible != 0
}

var (
	procFindWindowW              = windows.NewLazySystemDLL("user32.dll").NewProc("FindWindowW")
	procGetWindowThreadProcessId = windows.NewLazySystemDLL("user32.dll").NewProc("GetWindowThreadProcessId")
	procGetWinStation            = windows.NewLazySystemDLL("user32.dll").NewProc("GetProcessWindowStation")
	procGetUserObjInfo           = windows.NewLazySystemDLL("user32.dll").NewProc("GetUserObjectInformationW")
)
