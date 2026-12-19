// Package phonebox envía el estado de las descargas al panel PhoneBox
// (https://github.com/ersinkoc/phonebox) instalado en este mismo equipo.
//
// Solo lo hace cuando el usuario ha instalado y activado allí el plugin de
// TelegramDL: esa es su autorización, así que no hace falta ningún ajuste aquí.
// Todo viaja por loopback y nunca sale del equipo por este camino.
package phonebox

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net"
	"net/http"
	"os"
	"path/filepath"
	"runtime"
	"strconv"
	"strings"
	"time"
)

const (
	// PluginID es el identificador del plugin y PushKey el valor que lee.
	PluginID = "telegramdl"
	PushKey  = "telegramdl.status"

	defaultPort = 8765
	// tickInterval marca el ritmo máximo de envío. PhoneBox guarda en disco
	// los valores que recibe, así que no conviene mandar uno cada instante.
	tickInterval = 2 * time.Second
	// checkInterval es cada cuánto se comprueba si el plugin sigue activo.
	checkInterval = 15 * time.Second
	// heartbeat reenvía el estado aunque no cambie, antes de que caduque.
	heartbeat = 20 * time.Second
	// valueTTL hace que el widget deje de mostrar datos si la aplicación se
	// cierra de golpe y nadie borra el valor.
	valueTTL = 45 * time.Second

	maxResponseBytes = 4 << 20
)

// Item es una descarga tal y como la enseña el widget.
type Item struct {
	ID       string  `json:"id"`
	Name     string  `json:"name"`
	Kind     string  `json:"kind,omitempty"`
	Status   string  `json:"status"`
	Progress float64 `json:"progress"`
	Current  int64   `json:"current"`
	Total    int64   `json:"total"`
	Speed    string  `json:"speed,omitempty"`
	ETA      string  `json:"eta,omitempty"`
}

// Status es el valor completo que recibe el plugin. Schema sube solo si un
// cambio impide que lo entienda un plugin anterior.
type Status struct {
	Schema     int    `json:"schema"`
	AppVersion string `json:"app_version"`
	SpeedBytes int64  `json:"speed_bytes"`
	Active     int    `json:"active"`
	Queued     int    `json:"queued"`
	Paused     int    `json:"paused"`
	Completed  int    `json:"completed"`
	Failed     int    `json:"failed"`
	DiskFree   int64  `json:"disk_free"`
	DiskTotal  int64  `json:"disk_total"`
	Items      []Item `json:"items"`
}

// Reporter vigila si PhoneBox quiere los datos y, en ese caso, se los envía.
type Reporter struct {
	snapshot func() Status
	onError  func(error)
	baseURL  func() string
	client   *http.Client

	enabled    bool
	lastCheck  time.Time
	lastSent   time.Time
	lastBody   []byte
	errorShown bool
}

// New crea el emisor. onError recibe como mucho un aviso por racha de fallos.
func New(snapshot func() Status, onError func(error)) *Reporter {
	return &Reporter{
		snapshot: snapshot,
		onError:  onError,
		baseURL:  localBaseURL,
		client: &http.Client{
			Timeout: 3 * time.Second,
			// Sin proxy: es una conversación con este mismo equipo, aunque el
			// sistema tenga un proxy configurado para lo demás.
			Transport: &http.Transport{
				Proxy:       nil,
				DialContext: (&net.Dialer{Timeout: time.Second}).DialContext,
			},
			CheckRedirect: func(*http.Request, []*http.Request) error { return http.ErrUseLastResponse },
		},
	}
}

// Run trabaja hasta que se cierra stop y entonces retira el valor enviado.
func (r *Reporter) Run(stop <-chan struct{}) {
	ticker := time.NewTicker(tickInterval)
	defer ticker.Stop()
	for {
		r.step(time.Now())
		select {
		case <-stop:
			if len(r.lastBody) > 0 {
				r.report(r.clear())
			}
			return
		case <-ticker.C:
		}
	}
}

func (r *Reporter) step(now time.Time) {
	if r.lastCheck.IsZero() || now.Sub(r.lastCheck) >= checkInterval {
		r.lastCheck = now
		enabled, err := r.pluginEnabled()
		if err != nil {
			// PhoneBox cerrado o sin instalar es lo normal en la mayoría de los
			// equipos: no es un fallo que merezca una línea en el registro.
			r.enabled = false
			r.lastBody = nil
			return
		}
		if r.enabled && !enabled && len(r.lastBody) > 0 {
			r.report(r.clear())
		}
		r.enabled = enabled
	}
	if !r.enabled {
		return
	}

	body, err := json.Marshal(r.snapshot())
	if err != nil {
		r.report(fmt.Errorf("encode status: %w", err))
		return
	}
	if bytes.Equal(body, r.lastBody) && now.Sub(r.lastSent) < heartbeat {
		return
	}
	url := fmt.Sprintf("/api/push/%s?ttl=%d", PushKey, int(valueTTL.Seconds()))
	if _, err := r.do(http.MethodPost, url, body); err != nil {
		r.report(fmt.Errorf("send status: %w", err))
		return
	}
	r.lastBody = body
	r.lastSent = now
	r.errorShown = false
}

// pluginEnabled pregunta a PhoneBox si el plugin está instalado y encendido.
func (r *Reporter) pluginEnabled() (bool, error) {
	data, err := r.do(http.MethodGet, "/api/plugins", nil)
	if err != nil {
		return false, err
	}
	var list struct {
		Plugins []struct {
			ID     string `json:"id"`
			Status string `json:"status"`
		} `json:"plugins"`
	}
	if err := json.Unmarshal(data, &list); err != nil {
		return false, fmt.Errorf("decode plugins: %w", err)
	}
	for _, p := range list.Plugins {
		if p.ID == PluginID {
			return p.Status == "on", nil
		}
	}
	return false, nil
}

func (r *Reporter) clear() error {
	r.lastBody = nil
	_, err := r.do(http.MethodDelete, "/api/push/"+PushKey, nil)
	return err
}

func (r *Reporter) do(method, path string, body []byte) ([]byte, error) {
	req, err := http.NewRequestWithContext(context.Background(), method, r.baseURL()+path, bytes.NewReader(body))
	if err != nil {
		return nil, err
	}
	if body != nil {
		req.Header.Set("Content-Type", "application/json")
	}
	res, err := r.client.Do(req)
	if err != nil {
		return nil, err
	}
	data, readErr := io.ReadAll(io.LimitReader(res.Body, maxResponseBytes))
	if err := res.Body.Close(); err != nil && readErr == nil {
		readErr = err
	}
	if res.StatusCode < 200 || res.StatusCode > 299 {
		return nil, fmt.Errorf("PhoneBox answered %d", res.StatusCode)
	}
	return data, readErr
}

func (r *Reporter) report(err error) {
	if err == nil || r.errorShown || r.onError == nil {
		return
	}
	r.errorShown = true
	r.onError(err)
}

// localBaseURL da la dirección de PhoneBox. El agente anota su puerto en un
// archivo cada vez que arranca, por si el usuario cambió el habitual.
func localBaseURL() string {
	port := defaultPort
	if dir := configDir(); dir != "" {
		// Si no se puede leer se usa el puerto habitual: no tener PhoneBox
		// instalado también acaba aquí y no es un error.
		if data, err := os.ReadFile(filepath.Join(dir, "running-port")); err == nil {
			if n, err := strconv.Atoi(strings.TrimSpace(string(data))); err == nil && n > 0 && n < 65536 {
				port = n
			}
		}
	}
	return fmt.Sprintf("http://127.0.0.1:%d", port)
}

func configDir() string {
	if runtime.GOOS == "linux" {
		if dir := os.Getenv("XDG_CONFIG_HOME"); dir != "" {
			return filepath.Join(dir, "PhoneBox")
		}
	}
	// %APPDATA% en Windows, ~/Library/Application Support en macOS, ~/.config
	// en Linux: las mismas carpetas que usa PhoneBox.
	dir, err := os.UserConfigDir()
	if err != nil {
		return ""
	}
	return filepath.Join(dir, "PhoneBox")
}
