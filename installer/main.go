//go:build windows

// Sharkoxy installer / uninstaller. One small exe, no dependencies:
//
//	Sharkoxy-Setup.exe             installs for the current user (no admin rights needed)
//	<install dir>\Uninstall.exe    removes it again
package main

import (
	_ "embed"
	"fmt"
	"net"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"syscall"
	"time"
	"unsafe"
)

//go:embed payload/Sharkoxy.exe
var appExe []byte

//go:embed sharkoxy.ico
var appIco []byte

const (
	appName   = "Sharkoxy"
	uninstKey = `HKCU\Software\Microsoft\Windows\CurrentVersion\Uninstall\Sharkoxy`
)

// A var (not const) so a local pre-release installer can be labelled with
// -ldflags "-X main.version=1.99.1" (the linker symbol path for a package main build).
var version = "2.0.0"

var (
	user32     = syscall.NewLazyDLL("user32.dll")
	msgBoxProc = user32.NewProc("MessageBoxW")
)

const (
	mbOK, mbYesNo, mbIconInfo, mbIconQuestion, mbIconError = 0x0, 0x4, 0x40, 0x20, 0x10
	mbDefault2                                             = 0x100
	idYes                                                  = 6
)

// silent mode (for scripts and package managers): /S, /silent, /quiet or /VERYSILENT. No windows, answers are the safe defaults.
var silent = func() bool {
	for _, a := range os.Args[1:] {
		switch strings.ToLower(a) {
		case "/s", "-s", "/silent", "-silent", "/quiet", "/verysilent", "/qn":
			return true
		}
	}
	return false
}()

// osLang picks the message language from the Windows display language.
var osLang = func() int {
	r, _, _ := syscall.NewLazyDLL("kernel32.dll").NewProc("GetUserDefaultUILanguage").Call()
	switch r & 0x3ff {
	case 0x04:
		return 1 // Chinese
	case 0x19:
		return 2 // Russian
	}
	return 0
}()

var words = map[string][2]string{
	"Sharkoxy Setup":        {"Sharkoxy 安装程序", "Установка Sharkoxy"},
	"Uninstall Sharkoxy":    {"卸载 Sharkoxy", "Удаление Sharkoxy"},
	"Install Sharkoxy":      {"为您的 Windows 账户安装 Sharkoxy", "Установить Sharkoxy для вашей учётной записи Windows"},
	"It will be placed in:": {"安装位置：", "Будет установлено в:"},
	"A Start menu and desktop shortcut are created. No administrator rights needed.": {"将创建开始菜单和桌面快捷方式。无需管理员权限。", "Будут созданы ярлыки в меню «Пуск» и на рабочем столе. Права администратора не нужны."},
	"Install failed:":        {"安装失败：", "Не удалось установить:"},
	"Sharkoxy is installed.": {"Sharkoxy 已安装。", "Sharkoxy установлен."},
	"Note: sing-box.exe was not included. Sharkoxy will ask to download it on first start.": {"注意：未包含 sing-box.exe。首次启动时 Sharkoxy 会提示下载。", "Примечание: sing-box.exe не входит в комплект. Sharkoxy предложит скачать его при первом запуске."},
	"Launch Sharkoxy now?":                                   {"现在启动 Sharkoxy 吗？", "Запустить Sharkoxy сейчас?"},
	"Also delete your profiles, settings and logs?":          {"同时删除您的订阅、设置和日志吗？", "Также удалить ваши профили, настройки и журналы?"},
	"Choose No to keep them (handy if you reinstall later).": {"选择“否”可保留（以后重新安装时很方便）。", "Выберите «Нет», чтобы сохранить их (удобно при повторной установке)."},
	"Sharkoxy was removed from this PC.":                     {"Sharkoxy 已从此电脑中移除。", "Sharkoxy удалён с этого компьютера."},
	"Your settings are kept in:":                             {"您的设置保存在：", "Ваши настройки сохранены в:"},
	"Remove Sharkoxy from this PC?":                          {"要从此电脑中移除 Sharkoxy 吗？", "Удалить Sharkoxy с этого компьютера?"},
	"The bundled sing-box files could not be unpacked:":      {"无法解压内置的 sing-box 文件：", "Не удалось распаковать встроенные файлы sing-box:"},
	"The bundled engine did not match the expected checksum, so it was not installed. Sharkoxy will ask to download it on first start.": {"内置引擎与预期校验值不符，因此未安装。首次启动时 Sharkoxy 会提示下载。", "Встроенный движок не совпал с ожидаемой контрольной суммой и не был установлен. При первом запуске Sharkoxy предложит скачать его."},
}

// L returns s in the Windows display language (English when there is no translation).
func L(s string) string {
	if osLang == 0 {
		return s
	}
	if w, ok := words[s]; ok {
		return w[osLang-1]
	}
	return s
}

func msgBox(title, text string, flags uintptr) int {
	if silent {
		if flags&mbDefault2 != 0 {
			return 7 // "No": keep the person's data
		}
		if flags&0xF != mbYesNo {
			return 1 // OK
		}
		return idYes
	}
	t, _ := syscall.UTF16PtrFromString(text)
	c, _ := syscall.UTF16PtrFromString(L(title))
	r, _, _ := msgBoxProc.Call(0, uintptr(unsafe.Pointer(t)), uintptr(unsafe.Pointer(c)), flags|0x10000) // MB_SETFOREGROUND
	return int(r)
}

func hidden(name string, args ...string) *exec.Cmd {
	c := exec.Command(name, args...)
	c.SysProcAttr = &syscall.SysProcAttr{HideWindow: true, CreationFlags: 0x08000000}
	return c
}

func installDir() string {
	base := os.Getenv("LOCALAPPDATA")
	if base == "" {
		base, _ = os.UserHomeDir()
	}
	return filepath.Join(base, "Programs", appName)
}

func startMenuDir() string {
	return filepath.Join(os.Getenv("APPDATA"), `Microsoft\Windows\Start Menu\Programs`)
}
func desktopDir() string { return filepath.Join(os.Getenv("USERPROFILE"), "Desktop") }

func psq(s string) string { return "'" + strings.ReplaceAll(s, "'", "''") + "'" }

func makeShortcut(lnk, target, icon string) error {
	script := fmt.Sprintf(`$s=(New-Object -ComObject WScript.Shell).CreateShortcut(%s);$s.TargetPath=%s;$s.WorkingDirectory=%s;$s.IconLocation=%s;$s.Description='Sharkoxy';$s.Save()`,
		psq(lnk), psq(target), psq(filepath.Dir(target)), psq(icon))
	return hidden("powershell", "-NoProfile", "-ExecutionPolicy", "Bypass", "-Command", script).Run()
}

func readControlToken() string {
	dir := os.Getenv("SHARKOXY_DATA")
	if dir == "" {
		dir = filepath.Join(os.Getenv("APPDATA"), appName)
	}
	b, err := os.ReadFile(filepath.Join(dir, "control.token"))
	if err != nil {
		return ""
	}
	s := strings.TrimSpace(string(b))
	if len(s) < 16 || len(s) > 128 {
		return ""
	}
	for i := 0; i < len(s); i++ {
		c := s[i]
		if !((c >= '0' && c <= '9') || (c >= 'a' && c <= 'f') || (c >= 'A' && c <= 'F')) {
			return ""
		}
	}
	return s
}

// quitApp asks a running Sharkoxy to close itself (it restores the system proxy and removes its tray icon),
// then falls back to killing it.
func quitApp() {
	// a bare HTTP request keeps the installer small (no net/http)
	if c, err := net.DialTimeout("tcp", "127.0.0.1:17800", 800*time.Millisecond); err == nil {
		_ = c.SetDeadline(time.Now().Add(2 * time.Second))
		hdr := "POST /_quit HTTP/1.1\r\nHost: 127.0.0.1:17800\r\nX-Sharkoxy: 1\r\n"
		if tok := readControlToken(); tok != "" {
			hdr += "X-Token: " + tok + "\r\n"
		}
		_, _ = c.Write([]byte(hdr + "Content-Length: 0\r\nConnection: close\r\n\r\n"))
		buf := make([]byte, 64)
		_, _ = c.Read(buf)
		c.Close()
		for i := 0; i < 20; i++ { // wait up to ~5 s for it to leave
			time.Sleep(250 * time.Millisecond)
			c, err := net.DialTimeout("tcp", "127.0.0.1:17800", 200*time.Millisecond)
			if err != nil {
				break
			}
			c.Close()
		}
	}
	killApp()
}

func killApp() {
	_ = hidden("taskkill", "/F", "/T", "/IM", "Sharkoxy.exe").Run()
	_ = hidden("taskkill", "/F", "/T", "/IM", "sing-box.exe").Run()
}

// removeLegacy cleans up an install made before the project was renamed from FastNode.
func removeLegacy() {
	_ = hidden("taskkill", "/F", "/T", "/IM", "FastNode.exe").Run()
	_ = hidden("reg", "delete", `HKCU\Software\Microsoft\Windows\CurrentVersion\Uninstall\FastNode`, "/f").Run()
	_ = hidden("reg", "delete", `HKCU\Software\Microsoft\Windows\CurrentVersion\Run`, "/v", "FastNode", "/f").Run()
	_ = os.Remove(filepath.Join(startMenuDir(), "FastNode.lnk"))
	_ = os.Remove(filepath.Join(desktopDir(), "FastNode.lnk"))
	if base := os.Getenv("LOCALAPPDATA"); base != "" {
		_ = os.RemoveAll(filepath.Join(base, "Programs", "FastNode"))
	}
}

func install() error {
	dir := installDir()
	quitApp()
	removeLegacy() // upgrading over a running copy
	if err := os.MkdirAll(dir, 0o755); err != nil {
		return err
	}
	exe := filepath.Join(dir, "Sharkoxy.exe")
	if err := os.WriteFile(exe, appExe, 0o755); err != nil {
		return fmt.Errorf("could not write %s: %v", exe, err)
	}
	ico := filepath.Join(dir, "Sharkoxy.ico")
	_ = os.WriteFile(ico, appIco, 0o644)

	// core bundled into this installer (zip appended to the exe). Only the official, hash-pinned zip is
	// trusted: a local program could append another zip to the downloaded installer before it is run.
	bundled := false
	if self, err := os.Executable(); err == nil {
		sum, herr := trailerSHA256(self)
		if herr == nil && sum != "" && sum != bundledZipSHA256 {
			msgBox("Sharkoxy Setup", L("The bundled engine did not match the expected checksum, so it was not installed. Sharkoxy will ask to download it on first start."), mbOK|mbIconError)
		} else if ok, err := extractTrailer(self, dir); err != nil {
			msgBox("Sharkoxy Setup", L("The bundled sing-box files could not be unpacked:")+"\n"+err.Error(), mbOK|mbIconError)
		} else {
			bundled = ok
		}
	}
	// otherwise keep a core that sits next to the installer
	if self, err := os.Executable(); err == nil && !bundled {
		if b, err := os.ReadFile(filepath.Join(filepath.Dir(self), "sing-box.exe")); err == nil {
			_ = os.WriteFile(filepath.Join(dir, "sing-box.exe"), b, 0o755)
		}
	}
	// the uninstaller is this same program
	un := filepath.Join(dir, "Uninstall.exe")
	if self, err := os.Executable(); err == nil {
		_ = copyExeOnly(self, un) // without the bundled zip
	}
	_ = makeShortcut(filepath.Join(startMenuDir(), appName+".lnk"), exe, ico)
	_ = makeShortcut(filepath.Join(desktopDir(), appName+".lnk"), exe, ico)

	reg := func(name, typ, val string) {
		_ = hidden("reg", "add", uninstKey, "/v", name, "/t", typ, "/d", val, "/f").Run()
	}
	reg("DisplayName", "REG_SZ", appName)
	reg("DisplayVersion", "REG_SZ", version)
	reg("Publisher", "REG_SZ", appName)
	reg("DisplayIcon", "REG_SZ", ico)
	reg("InstallLocation", "REG_SZ", dir)
	reg("UninstallString", "REG_SZ", `"`+un+`" /uninstall`)
	reg("NoModify", "REG_DWORD", "1")
	reg("NoRepair", "REG_DWORD", "1")
	return nil
}

func uninstall() {
	dir := installDir()
	data := filepath.Join(os.Getenv("APPDATA"), appName)
	quitApp()
	// never leave Windows pointing at a proxy that no longer exists
	const inet = `HKCU\Software\Microsoft\Windows\CurrentVersion\Internet Settings`
	if out, err := hidden("reg", "query", inet, "/v", "ProxyServer").Output(); err == nil && strings.Contains(string(out), "127.0.0.1:") {
		_ = hidden("reg", "add", inet, "/v", "ProxyEnable", "/t", "REG_DWORD", "/d", "0", "/f").Run()
		_ = hidden("reg", "delete", inet, "/v", "ProxyServer", "/f").Run()
	}
	_ = hidden("reg", "delete", `HKCU\Software\Microsoft\Windows\CurrentVersion\Run`, "/v", appName, "/f").Run()
	_ = hidden("reg", "delete", uninstKey, "/f").Run()
	_ = hidden("reg", "delete", `HKCU\Software\Classes\sharkoxy`, "/f").Run()
	for _, sc := range []string{"clash", "sing-box"} { // only if we were the one handling them
		k := `HKCU\Software\Classes\` + sc
		if out, err := hidden("reg", "query", k+`\shell\open\command`, "/ve").Output(); err == nil && strings.Contains(string(out), "Sharkoxy") {
			_ = hidden("reg", "delete", k, "/f").Run()
		}
	}
	_ = os.Remove(filepath.Join(startMenuDir(), appName+".lnk"))
	_ = os.Remove(filepath.Join(desktopDir(), appName+".lnk"))
	kept := true
	// default answer is No: a reinstall or a mistaken click must not cost anyone their subscriptions
	if msgBox("Uninstall Sharkoxy", L("Also delete your profiles, settings and logs?")+"\n\n"+L("Choose No to keep them (handy if you reinstall later)."), mbYesNo|mbIconQuestion|mbDefault2) == idYes {
		_ = os.RemoveAll(data)
		kept = false
	}
	// this exe lives in dir, so remove the folder from a helper once we have exited (retries while files unlock)
	_ = hidden("cmd", "/c", fmt.Sprintf(`for /l %%i in (1,1,15) do (rmdir /s /q "%s" 2>nul & if not exist "%s" exit /b & ping 127.0.0.1 -n 2 >nul)`, dir, dir)).Start()
	msg := L("Sharkoxy was removed from this PC.")
	if kept {
		msg += "\n\n" + L("Your settings are kept in:") + "\n" + data
	}
	msgBox("Uninstall Sharkoxy", msg, mbOK|mbIconInfo)
}

func main() {
	for _, a := range os.Args[1:] {
		if strings.EqualFold(a, "/uninstall") || strings.EqualFold(a, "-uninstall") {
			if msgBox("Uninstall Sharkoxy", L("Remove Sharkoxy from this PC?"), mbYesNo|mbIconQuestion) == idYes {
				uninstall()
			}
			return
		}
	}
	if msgBox("Sharkoxy Setup", instMsg(), mbYesNo|mbIconQuestion) != idYes {
		return
	}
	if err := install(); err != nil {
		msgBox("Sharkoxy Setup", L("Install failed:")+"\n"+err.Error(), mbOK|mbIconError)
		os.Exit(1)
	}
	note := ""
	if _, err := os.Stat(filepath.Join(installDir(), "sing-box.exe")); err != nil {
		note = "\n\n" + L("Note: sing-box.exe was not included. Sharkoxy will ask to download it on first start.")
	}
	if !silent && msgBox("Sharkoxy Setup", L("Sharkoxy is installed.")+note+"\n\n"+L("Launch Sharkoxy now?"), mbYesNo|mbIconInfo) == idYes {
		_ = exec.Command(filepath.Join(installDir(), "Sharkoxy.exe")).Start()
	}
}

func instMsg() string {
	head := "Install Sharkoxy " + version + " for your Windows account?"
	if osLang != 0 {
		head = L("Install Sharkoxy")
		if osLang == 1 {
			head += " " + version + "？"
		} else {
			head += " " + version + "?"
		}
	}
	return head + "\n\n" + L("It will be placed in:") + "\n" + installDir() + "\n\n" + L("A Start menu and desktop shortcut are created. No administrator rights needed.")
}
