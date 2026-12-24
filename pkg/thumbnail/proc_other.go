//go:build !windows

package thumbnail

import (
	"os"
	"os/exec"
	"path/filepath"
)

// hideCommandWindow no aplica fuera de Windows.
func hideCommandWindow(_ *exec.Cmd) {}

// findInstalledFFmpeg busca ffmpeg en rutas fijas habituales de macOS y Linux
// cuando el proceso no tiene el PATH actualizado.
func findInstalledFFmpeg() (string, error) {
	candidates := []string{
		"/opt/homebrew/bin/ffmpeg",
		"/usr/local/bin/ffmpeg",
		"/opt/local/bin/ffmpeg",
		"/usr/bin/ffmpeg",
		"/snap/bin/ffmpeg",
	}
	if home, err := os.UserHomeDir(); err == nil {
		candidates = append(candidates,
			filepath.Join(home, ".local", "bin", "ffmpeg"),
			filepath.Join(home, "bin", "ffmpeg"),
		)
	}
	for _, candidate := range candidates {
		if usableExecutable(candidate) {
			return candidate, nil
		}
	}
	return "", exec.ErrNotFound
}
