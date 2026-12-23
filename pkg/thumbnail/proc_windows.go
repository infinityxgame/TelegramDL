//go:build windows

package thumbnail

import (
	"log"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"syscall"

	"golang.org/x/sys/windows/registry"
)

// hideCommandWindow evita que ffmpeg abra una consola visible en Windows.
func hideCommandWindow(cmd *exec.Cmd) {
	cmd.SysProcAttr = &syscall.SysProcAttr{HideWindow: true}
}

// findInstalledFFmpeg busca ffmpeg.exe en el PATH actualizado del registro y
// en ubicaciones típicas de instaladores (winget, scoop, chocolatey, etc.).
func findInstalledFFmpeg() (string, error) {
	for _, dir := range registryPathDirs() {
		candidate := filepath.Join(dir, "ffmpeg.exe")
		if usableExecutable(candidate) {
			return candidate, nil
		}
	}

	var candidates []string
	addIfDir := func(dir, rel string) {
		if dir == "" {
			return
		}
		candidates = append(candidates, filepath.Join(dir, rel))
	}

	localAppData := os.Getenv("LOCALAPPDATA")
	if localAppData == "" {
		if cacheDir, err := os.UserCacheDir(); err == nil {
			localAppData = cacheDir
		}
	}
	addIfDir(localAppData, filepath.Join("Microsoft", "WinGet", "Links", "ffmpeg.exe"))
	addIfDir(localAppData, filepath.Join("Programs", "ffmpeg", "bin", "ffmpeg.exe"))
	addIfDir(os.Getenv("ProgramFiles"), filepath.Join("ffmpeg", "bin", "ffmpeg.exe"))
	addIfDir(os.Getenv("ProgramFiles(x86)"), filepath.Join("ffmpeg", "bin", "ffmpeg.exe"))
	if home, err := os.UserHomeDir(); err == nil {
		addIfDir(home, filepath.Join("scoop", "shims", "ffmpeg.exe"))
	}
	candidates = append(candidates,
		`C:\ffmpeg\bin\ffmpeg.exe`,
		`C:\ProgramData\chocolatey\bin\ffmpeg.exe`,
	)

	// winget instala Gyan.FFmpeg en Packages\<id>_<origen>\<version>\bin.
	if localAppData != "" {
		patterns := []string{
			filepath.Join(localAppData, "Microsoft", "WinGet", "Packages", "*FFmpeg*", "*", "bin", "ffmpeg.exe"),
			filepath.Join(os.Getenv("ProgramFiles"), "ffmpeg*", "bin", "ffmpeg.exe"),
		}
		for _, pattern := range patterns {
			matches, err := filepath.Glob(pattern)
			if err != nil {
				// Un patrón con comodines sobre una ruta normal no debería fallar,
				// pero se sigue con el resto de candidatos si ocurre.
				continue
			}
			candidates = append(candidates, matches...)
		}
	}

	for _, candidate := range candidates {
		if usableExecutable(candidate) {
			return candidate, nil
		}
	}
	return "", exec.ErrNotFound
}

// registryPathDirs lee el PATH de usuario y de máquina aunque el proceso actual
// conserve una copia antigua del entorno heredada antes de una instalación.
func registryPathDirs() []string {
	locations := []struct {
		root registry.Key
		path string
	}{
		{registry.LOCAL_MACHINE, `SYSTEM\CurrentControlSet\Control\Session Manager\Environment`},
		{registry.CURRENT_USER, `Environment`},
	}
	var dirs []string
	for _, location := range locations {
		key, err := registry.OpenKey(location.root, location.path, registry.QUERY_VALUE)
		if err != nil {
			// La clave puede no existir o no ser legible; se omiten sus entradas.
			continue
		}
		value, _, valueErr := key.GetStringValue("Path")
		if closeErr := key.Close(); closeErr != nil {
			log.Printf("[THUMBNAIL] could not close registry key: %v", closeErr)
		}
		if valueErr != nil {
			continue
		}
		for _, dir := range filepath.SplitList(os.ExpandEnv(value)) {
			dir = strings.Trim(strings.TrimSpace(dir), `"`)
			if dir != "" {
				dirs = append(dirs, dir)
			}
		}
	}
	return dirs
}
