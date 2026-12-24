// Package thumbnail generates and caches file previews using the system ffmpeg.
package thumbnail

import (
	"bytes"
	"context"
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"fmt"
	"log"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"sync"
	"time"

	"tgdown/pkg/downloader"
	"tgdown/pkg/storage"
)

// MediaType is the kind of media whose thumbnail can be generated.
type MediaType string

const (
	MediaVideo MediaType = "video"
	MediaPhoto MediaType = "photo"
	MediaAudio MediaType = "audio"
)

// Outcome describes the result of Resolve without treating missing previews
// (audio without embedded cover, ineligible items) as errors.
type Outcome int

const (
	OutcomeNone Outcome = iota
	OutcomeReady
	OutcomeFFmpegMissing
)

// Manager generates thumbnails on demand and keeps them under cacheDir.
type Manager struct {
	cacheDir string
	timeout  time.Duration
	sem      chan struct{}
	locks    sync.Map

	lookPath func(string) (string, error)
	run      func(context.Context, string, []string) error
}

// NewManager creates a thumbnail manager that stores cached images in cacheDir.
func NewManager(cacheDir string) *Manager {
	cleanupLegacyCache(cacheDir)
	return &Manager{
		cacheDir: cacheDir,
		timeout:  20 * time.Second,
		sem:      make(chan struct{}, 2),
		lookPath: defaultLookPath,
		run:      runFFmpeg,
	}
}

// cleanupLegacyCache borra las miniaturas del formato anterior (hash plano sin
// prefijo de elemento). Eran imposibles de asociar a un ID al eliminar una
// entrada del historial; se regeneran bajo demanda con el formato nuevo.
func cleanupLegacyCache(cacheDir string) {
	if strings.TrimSpace(cacheDir) == "" {
		return
	}
	entries, err := os.ReadDir(cacheDir)
	if err != nil {
		if !errors.Is(err, os.ErrNotExist) {
			log.Printf("[THUMBNAIL] could not inspect cache directory %s: %v", cacheDir, err)
		}
		return
	}
	for _, entry := range entries {
		if entry.IsDir() {
			continue
		}
		name := entry.Name()
		var isLegacy bool
		switch {
		case strings.HasSuffix(name, ".jpg"):
			isLegacy = len(name) == 64+len(".jpg")
		case strings.HasSuffix(name, ".none"):
			isLegacy = len(name) == 64+len(".none")
		}
		if !isLegacy {
			continue
		}
		path := filepath.Join(cacheDir, name)
		if err := os.Remove(path); err != nil && !errors.Is(err, os.ErrNotExist) {
			log.Printf("[THUMBNAIL] could not remove legacy cached thumbnail %s: %v", path, err)
		}
	}
}

// defaultLookPath busca ffmpeg en el PATH del proceso y, si el PATH quedó
// desactualizado (por ejemplo tras instalarlo con winget sin reiniciar el
// escritorio), recurre a las ubicaciones conocidas del sistema.
func defaultLookPath(name string) (string, error) {
	path, err := exec.LookPath(name)
	if err == nil {
		return path, nil
	}
	if name != "ffmpeg" {
		return "", err
	}
	return findInstalledFFmpeg()
}

func usableExecutable(path string) bool {
	info, err := os.Stat(path)
	return err == nil && info.Mode().IsRegular() && info.Size() > 0
}

// Available reports whether ffmpeg can be found in the current PATH.
func (m *Manager) Available() bool {
	if m == nil || m.lookPath == nil {
		return false
	}
	_, err := m.lookPath("ffmpeg")
	return err == nil
}

var (
	videoExtensions = extensionSet("mp4 mkv mov avi webm m4v flv wmv mpg mpeg mpe mpv m2v ts m2ts mts ogv vob 3gp 3g2 rm rmvb asf divx f4v hevc h264 h265")
	audioExtensions = extensionSet("mp3 m4a m4b wav flac ogg oga opus aac wma aiff aif alac ape mid midi amr ac3 dts mka")
	imageExtensions = extensionSet("jpg jpeg png webp gif bmp tif tiff svg heic heif avif ico jfif psd raw cr2 cr3 nef arw dng orf rw2")
)

func extensionSet(list string) map[string]struct{} {
	out := make(map[string]struct{}, len(strings.Fields(list)))
	for _, ext := range strings.Fields(list) {
		out[ext] = struct{}{}
	}
	return out
}

// Classify decides whether an item can have a thumbnail preview and which
// media type it belongs to. Backend kind wins so stickers are never treated as
// photos or videos.
func Classify(kind, fileName string) (MediaType, bool) {
	switch strings.ToLower(strings.TrimSpace(kind)) {
	case "video":
		return MediaVideo, true
	case "photo", "image":
		return MediaPhoto, true
	case "song", "audio":
		return MediaAudio, true
	case "sticker":
		return "", false
	}

	ext := strings.TrimPrefix(strings.ToLower(filepath.Ext(strings.TrimSpace(fileName))), ".")
	if ext == "" {
		return "", false
	}
	if _, ok := videoExtensions[ext]; ok {
		return MediaVideo, true
	}
	if _, ok := audioExtensions[ext]; ok {
		return MediaAudio, true
	}
	if _, ok := imageExtensions[ext]; ok {
		return MediaPhoto, true
	}
	return "", false
}

// Resolve returns the cached JPEG path for item, generating it with ffmpeg when
// needed. A negative marker is persisted for items ffmpeg cannot thumbnail
// (for example audio without embedded cover) so they are not retried forever.
func (m *Manager) Resolve(ctx context.Context, item storage.DownloadItem, downloadFolder string) (string, Outcome, error) {
	if m == nil {
		return "", OutcomeFFmpegMissing, nil
	}
	mediaType, ok := Classify(item.Kind, item.FileName)
	if !ok {
		return "", OutcomeNone, nil
	}
	if !downloader.ItemFilePathTrusted(item, downloadFolder) {
		return "", OutcomeNone, nil
	}
	info, err := os.Stat(item.FilePath)
	if err != nil {
		if errors.Is(err, os.ErrNotExist) {
			// Un archivo borrado a mano en el historial no es un fallo accionable.
			return "", OutcomeNone, nil
		}
		return "", OutcomeNone, fmt.Errorf("stat thumbnail source: %w", err)
	}
	if !info.Mode().IsRegular() {
		return "", OutcomeNone, nil
	}

	key := cacheKey(item.ID, item.FilePath, info)
	jpegPath := filepath.Join(m.cacheDir, key+".jpg")
	missingPath := filepath.Join(m.cacheDir, key+".none")

	if ready, err := regularFileExists(jpegPath); err != nil {
		return "", OutcomeNone, fmt.Errorf("stat cached thumbnail: %w", err)
	} else if ready {
		return jpegPath, OutcomeReady, nil
	}
	if missing, err := regularFileExists(missingPath); err != nil {
		return "", OutcomeNone, fmt.Errorf("stat thumbnail marker: %w", err)
	} else if missing {
		return "", OutcomeNone, nil
	}
	if !m.Available() {
		return "", OutcomeFFmpegMissing, nil
	}

	lockValue, _ := m.locks.LoadOrStore(key, &sync.Mutex{})
	lock := lockValue.(*sync.Mutex)
	lock.Lock()
	defer lock.Unlock()

	// Otra petición pudo generar la miniatura mientras se esperaba el candado.
	if ready, err := regularFileExists(jpegPath); err != nil {
		return "", OutcomeNone, fmt.Errorf("stat cached thumbnail: %w", err)
	} else if ready {
		return jpegPath, OutcomeReady, nil
	}
	if missing, err := regularFileExists(missingPath); err != nil {
		return "", OutcomeNone, fmt.Errorf("stat thumbnail marker: %w", err)
	} else if missing {
		return "", OutcomeNone, nil
	}

	ffmpegPath, err := m.lookPath("ffmpeg")
	if err != nil {
		return "", OutcomeFFmpegMissing, nil
	}
	if err := os.MkdirAll(m.cacheDir, 0o700); err != nil {
		return "", OutcomeNone, fmt.Errorf("create thumbnail cache: %w", err)
	}
	tmpFile, err := os.CreateTemp(m.cacheDir, "thumb-*.jpg")
	if err != nil {
		return "", OutcomeNone, fmt.Errorf("create temporary thumbnail: %w", err)
	}
	tmpPath := tmpFile.Name()
	if err := tmpFile.Close(); err != nil {
		if removeErr := os.Remove(tmpPath); removeErr != nil && !errors.Is(removeErr, os.ErrNotExist) {
			log.Printf("[THUMBNAIL] could not remove temporary file %s: %v", tmpPath, removeErr)
		}
		return "", OutcomeNone, fmt.Errorf("close temporary thumbnail: %w", err)
	}
	if err := os.Remove(tmpPath); err != nil && !errors.Is(err, os.ErrNotExist) {
		return "", OutcomeNone, fmt.Errorf("prepare temporary thumbnail: %w", err)
	}
	defer func() {
		if err := os.Remove(tmpPath); err != nil && !errors.Is(err, os.ErrNotExist) {
			log.Printf("[THUMBNAIL] could not remove temporary file %s: %v", tmpPath, err)
		}
	}()

	select {
	case m.sem <- struct{}{}:
		defer func() { <-m.sem }()
	case <-ctx.Done():
		return "", OutcomeNone, ctx.Err()
	}

	runCtx, cancel := context.WithTimeout(ctx, m.timeout)
	defer cancel()

	var lastErr error
	for i, args := range buildArgs(mediaType, item.FilePath, tmpPath) {
		if i > 0 {
			if err := os.Remove(tmpPath); err != nil && !errors.Is(err, os.ErrNotExist) {
				log.Printf("[THUMBNAIL] could not reset temporary file %s: %v", tmpPath, err)
			}
		}
		lastErr = m.run(runCtx, ffmpegPath, args)
		if lastErr == nil {
			if outputInfo, statErr := os.Stat(tmpPath); statErr == nil && outputInfo.Size() > 0 {
				if err := os.Rename(tmpPath, jpegPath); err != nil {
					return "", OutcomeNone, fmt.Errorf("store generated thumbnail: %w", err)
				}
				return jpegPath, OutcomeReady, nil
			}
			lastErr = errors.New("ffmpeg produced an empty thumbnail")
		}
		if ctx.Err() != nil {
			return "", OutcomeNone, ctx.Err()
		}
		if runCtx.Err() != nil {
			break
		}
	}
	if err := ctx.Err(); err != nil {
		return "", OutcomeNone, err
	}

	if lastErr == nil {
		lastErr = errors.New("ffmpeg did not produce a thumbnail")
	}
	log.Printf("[THUMBNAIL] could not generate preview for %s: %v", item.ID, lastErr)
	if err := os.WriteFile(missingPath, []byte("unavailable\n"), 0o600); err != nil {
		log.Printf("[THUMBNAIL] could not write negative cache marker %s: %v", missingPath, err)
	}
	return "", OutcomeNone, nil
}

// Remove borra las miniaturas y marcas de un elemento del historial. El
// nombre de caché incluye el hash del ID como prefijo para localizarlas sin
// depender de que el archivo original siga existiendo.
func (m *Manager) Remove(id string) {
	if m == nil || m.cacheDir == "" || strings.TrimSpace(id) == "" {
		return
	}
	prefix := cacheItemPrefix(id) + "-"
	entries, err := os.ReadDir(m.cacheDir)
	if err != nil {
		if !errors.Is(err, os.ErrNotExist) {
			log.Printf("[THUMBNAIL] could not inspect cache directory %s: %v", m.cacheDir, err)
		}
		return
	}
	for _, entry := range entries {
		if entry.IsDir() {
			continue
		}
		name := entry.Name()
		if !strings.HasPrefix(name, prefix) {
			continue
		}
		if !strings.HasSuffix(name, ".jpg") && !strings.HasSuffix(name, ".none") {
			continue
		}
		path := filepath.Join(m.cacheDir, name)
		if err := os.Remove(path); err != nil && !errors.Is(err, os.ErrNotExist) {
			log.Printf("[THUMBNAIL] could not remove cached thumbnail %s: %v", path, err)
		}
	}
}

// Clear borra todas las miniaturas cacheadas (por ejemplo al vaciar el
// historial completo).
func (m *Manager) Clear() {
	if m == nil || m.cacheDir == "" {
		return
	}
	entries, err := os.ReadDir(m.cacheDir)
	if err != nil {
		if !errors.Is(err, os.ErrNotExist) {
			log.Printf("[THUMBNAIL] could not inspect cache directory %s: %v", m.cacheDir, err)
		}
		return
	}
	for _, entry := range entries {
		if entry.IsDir() {
			continue
		}
		path := filepath.Join(m.cacheDir, entry.Name())
		if err := os.Remove(path); err != nil && !errors.Is(err, os.ErrNotExist) {
			log.Printf("[THUMBNAIL] could not remove cached thumbnail %s: %v", path, err)
		}
	}
}

func cacheItemPrefix(id string) string {
	sum := sha256.Sum256([]byte(id))
	return hex.EncodeToString(sum[:16])
}

func cacheKey(id, filePath string, info os.FileInfo) string {
	hash := sha256.New()
	if _, err := fmt.Fprintf(hash, "%s\x00%s\x00%d\x00%d", id, filePath, info.Size(), info.ModTime().UnixNano()); err != nil {
		// sha256.Hash.Write nunca falla, pero se registra para no ocultar el error.
		log.Printf("[THUMBNAIL] could not hash cache key for %s: %v", id, err)
	}
	return cacheItemPrefix(id) + "-" + hex.EncodeToString(hash.Sum(nil))
}

func regularFileExists(path string) (bool, error) {
	info, err := os.Stat(path)
	if err == nil {
		return info.Mode().IsRegular(), nil
	}
	if errors.Is(err, os.ErrNotExist) {
		return false, nil
	}
	return false, err
}

func buildArgs(mediaType MediaType, sourcePath, outputPath string) [][]string {
	scaleFilter := "scale=320:320:force_original_aspect_ratio=decrease"
	outputArgs := []string{"-frames:v", "1", "-vf", scaleFilter, "-q:v", "4", outputPath}
	base := []string{"-hide_banner", "-loglevel", "error", "-y"}

	switch mediaType {
	case MediaVideo:
		// Un segundo de margen evita el primer fotograma negro; si el video es
		// más corto o falla ese punto, se reintenta desde el principio.
		withSeek := append(append([]string{}, base...), "-ss", "1", "-i", sourcePath, "-map", "0:v:0")
		withSeek = append(withSeek, outputArgs...)
		fromStart := append(append([]string{}, base...), "-i", sourcePath, "-map", "0:v:0")
		fromStart = append(fromStart, outputArgs...)
		return [][]string{withSeek, fromStart}
	default:
		// Fotos y audio con portada incrustada exponen un flujo de video 0:v:0.
		// Si un audio no trae portada, ffmpeg termina con error y queda marcado.
		args := append(append([]string{}, base...), "-i", sourcePath, "-map", "0:v:0")
		args = append(args, outputArgs...)
		return [][]string{args}
	}
}

func runFFmpeg(ctx context.Context, ffmpegPath string, args []string) error {
	cmd := exec.CommandContext(ctx, ffmpegPath, args...)
	hideCommandWindow(cmd)
	var stderr bytes.Buffer
	cmd.Stderr = &stderr
	if err := cmd.Run(); err != nil {
		if message := strings.TrimSpace(stderr.String()); message != "" {
			return fmt.Errorf("%w: %s", err, message)
		}
		return err
	}
	return nil
}
