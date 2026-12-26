package telegram

import (
	"context"
	"os"
	"path/filepath"
	"testing"

	"github.com/gotd/td/tg"
)

// TestInitClientRechazaAPIIDInvalidoSinDestruirEstado cubre el fix SEC-01:
// un api_id inválido debe devolver error SIN ejecutar stopRunning() y sin
// mutar el manejador, de modo que la sesión MTProto viva no muera porque un
// atacante envíe credenciales corruptas a /api/auth/credentials.
//
// Se construye a mano en vez de NewClientManager para no tocar ~/.tgdown ni
// la sesión real del usuario durante los tests.
func TestInitClientRechazaAPIIDInvalidoSinDestruirEstado(t *testing.T) {
	cm := &ClientManager{}
	cm.apiID = 42
	cm.generation = 7

	if err := cm.InitClient("basura", "abc"); err == nil {
		t.Fatal("un api_id inválido debe devolver error")
	}
	if cm.apiID != 42 {
		t.Fatalf("cm.apiID fue modificado: got %d, want 42", cm.apiID)
	}
	if cm.generation != 7 {
		t.Fatalf("cm.generation fue modificado: got %d, want 7", cm.generation)
	}
	if cm.client != nil {
		t.Fatal("cm.client no debe destruirse cuando la validación falla")
	}
	if cm.dcPools != nil || cm.dcClients != nil {
		t.Fatal("los mapas de DC no deben reponerse: stopRunning() no debe ejecutarse en un error de validación")
	}
}

// TestHaySesionGuardada cubre el guard que pkg/server usará para permitir el
// setup de /api/auth/ sin token solo mientras no exista sesión guardada
// (SECURITY_FIXPLAN.md §1.3).
func TestHaySesionGuardada(t *testing.T) {
	dir := t.TempDir()

	// (a) Fichero de sesión existente → true.
	conSesion := filepath.Join(dir, "tg_session.json")
	if err := os.WriteFile(conSesion, []byte(`{"dc_id":2}`), 0o600); err != nil {
		t.Fatalf("no se pudo crear el fichero de sesión de prueba: %v", err)
	}
	cmCon := &ClientManager{sessionPath: conSesion}
	if !cmCon.HaySesionGuardada() {
		t.Error("con el fichero de sesión presente debe devolver true")
	}

	// (b) Path inexistente → false.
	cmSin := &ClientManager{sessionPath: filepath.Join(dir, "sesion_inexistente.json")}
	if cmSin.HaySesionGuardada() {
		t.Error("sin fichero de sesión debe devolver false")
	}

	// (c) Nil-safe: un manejador nulo no tiene sesión y no debe paniquear.
	var cmNulo *ClientManager
	if cmNulo.HaySesionGuardada() {
		t.Error("un ClientManager nil debe devolver false")
	}
}

// TestHasAuthorizedSession cubre la diferencia entre un fichero de sesión
// creado por gotd al conectar (auth pendiente) y una sesión realmente
// autorizada. La puerta de setup debe seguir abierta mientras el login no ha
// terminado.
func TestHasAuthorizedSession(t *testing.T) {
	dir := t.TempDir()
	sessionFile := filepath.Join(dir, "tg_session.json")
	if err := os.WriteFile(sessionFile, []byte(`{"dc_id":2}`), 0o600); err != nil {
		t.Fatalf("no se pudo crear el fichero de sesión de prueba: %v", err)
	}

	// Sin fichero de sesión no hay sesión autorizada, aunque la evidencia diga
	// otra cosa.
	store := &mockEvidenceStore{}
	cmSinFichero := &ClientManager{
		sessionPath:  filepath.Join(dir, "no-existe.json"),
		sessionStore: store,
	}
	if cmSinFichero.HasAuthorizedSession() {
		t.Error("sin fichero de sesión no debe considerarse autorizada")
	}

	// Fichero recién creado con autenticación pendiente → false. Es el caso
	// que rompía el primer login (send-code/QR).
	pending := &mockEvidenceStore{pending: true}
	cmPending := &ClientManager{sessionPath: sessionFile, sessionStore: pending}
	if cmPending.HasAuthorizedSession() {
		t.Error("con autenticación pendiente no debe considerarse sesión autorizada")
	}

	// Evidencia de sesión autorizada → true.
	authorized := &mockEvidenceStore{
		sessionID: "user_123",
		user:      &UserInfo{ID: 123, Phone: "+34600112233"},
	}
	cmAuthorized := &ClientManager{sessionPath: sessionFile, sessionStore: authorized}
	if !cmAuthorized.HasAuthorizedSession() {
		t.Error("con evidencia autorizada debe devolver true")
	}

	// Sin evidencia guardada (instalación anterior) pero con fichero de sesión
	// existente → true por seguridad para no abrir la puerta de setup.
	legacy := &mockEvidenceStore{}
	cmLegacy := &ClientManager{sessionPath: sessionFile, sessionStore: legacy}
	if !cmLegacy.HasAuthorizedSession() {
		t.Error("con fichero existente y sin evidencia debe conservar el criterio conservador")
	}

	// Nil-safe.
	var cmNil *ClientManager
	if cmNil.HasAuthorizedSession() {
		t.Error("un ClientManager nil debe devolver false")
	}
}

// TestRegisterUpdateHandlersDispatchesMessages cubre la regresión que dejó la
// escucha muda: el dispatcher se pasaba al manager de updates, pero sin
// handlers registrados los mensajes se descartaban sin llegar al callback.
func TestRegisterUpdateHandlersDispatchesMessages(t *testing.T) {
	cm := &ClientManager{
		dispatcher:          tg.NewUpdateDispatcher(),
		channelAccessHashes: make(map[int64]int64),
		userAccessHashes:    make(map[int64]int64),
		chatNames:           make(map[int64]string),
		chatUsernames:       make(map[int64]string),
	}
	cm.registerUpdateHandlers()

	var received []*tg.Message
	cm.SetMessageCallback(func(_ context.Context, _ tg.Entities, msg *tg.Message) error {
		received = append(received, msg)
		return nil
	})

	msg := &tg.Message{ID: 42, Message: "hello"}
	update := &tg.UpdateNewMessage{Message: msg}
	if err := cm.dispatcher.Handle(context.Background(), &tg.Updates{
		Updates: []tg.UpdateClass{update},
	}); err != nil {
		t.Fatalf("dispatcher.Handle devolvió error: %v", err)
	}

	if len(received) != 1 {
		t.Fatalf("el callback recibió %d mensajes, want 1", len(received))
	}
	if received[0].ID != msg.ID {
		t.Fatalf("mensaje entregado ID=%d, want %d", received[0].ID, msg.ID)
	}
}

// TestRegisterUpdateHandlersDispatchesEphemeralMessages cubre los mensajes
// visibles solo para la cuenta (efímeros): llegan en su propio update y no por
// OnNewMessage, así que sin su handler se perdían sin dejar rastro.
func TestRegisterUpdateHandlersDispatchesEphemeralMessages(t *testing.T) {
	cm := &ClientManager{
		dispatcher:          tg.NewUpdateDispatcher(),
		channelAccessHashes: make(map[int64]int64),
		userAccessHashes:    make(map[int64]int64),
		chatNames:           make(map[int64]string),
		chatUsernames:       make(map[int64]string),
	}
	cm.registerUpdateHandlers()

	var received []*tg.EphemeralMessage
	cm.SetEphemeralMessageCallback(func(_ context.Context, _ tg.Entities, msg *tg.EphemeralMessage) error {
		received = append(received, msg)
		return nil
	})

	eph := tg.EphemeralMessage{
		ID:      7,
		Message: "private reply",
		PeerID:  &tg.PeerChannel{ChannelID: 10},
	}
	if err := cm.dispatcher.Handle(context.Background(), &tg.Updates{
		Updates: []tg.UpdateClass{&tg.UpdateNewEphemeralMessage{Message: eph}},
	}); err != nil {
		t.Fatalf("dispatcher.Handle devolvió error: %v", err)
	}

	if len(received) != 1 {
		t.Fatalf("el callback efímero recibió %d mensajes, want 1", len(received))
	}
	if received[0].ID != eph.ID || received[0].Message != eph.Message {
		t.Fatalf("mensaje efímero entregado inesperado: %+v", received[0])
	}
}

func TestShouldEnableWebSocket(t *testing.T) {
	os.Unsetenv("TGDL_USE_WS")
	os.Unsetenv("TGDL_WEBSOCKET")

	if shouldEnableWebSocket() {
		t.Error("shouldEnableWebSocket() debe ser false cuando no se pasa flag ni env var")
	}

	os.Setenv("TGDL_USE_WS", "1")
	if !shouldEnableWebSocket() {
		t.Error("shouldEnableWebSocket() debe ser true con TGDL_USE_WS=1")
	}
	os.Unsetenv("TGDL_USE_WS")

	os.Setenv("TGDL_WEBSOCKET", "true")
	if !shouldEnableWebSocket() {
		t.Error("shouldEnableWebSocket() debe ser true con TGDL_WEBSOCKET=true")
	}
	os.Unsetenv("TGDL_WEBSOCKET")
}

func TestShouldDisableIPv6(t *testing.T) {
	os.Unsetenv("TGDL_NO_IPV6")
	os.Unsetenv("TGDL_DISABLE_IPV6")

	if shouldDisableIPv6() {
		t.Error("shouldDisableIPv6() debe ser false cuando no se pasa flag ni env var")
	}

	os.Setenv("TGDL_NO_IPV6", "1")
	if !shouldDisableIPv6() {
		t.Error("shouldDisableIPv6() debe ser true con TGDL_NO_IPV6=1")
	}
	os.Unsetenv("TGDL_NO_IPV6")

	os.Setenv("TGDL_DISABLE_IPV6", "true")
	if !shouldDisableIPv6() {
		t.Error("shouldDisableIPv6() debe ser true con TGDL_DISABLE_IPV6=true")
	}
	os.Unsetenv("TGDL_DISABLE_IPV6")
}
