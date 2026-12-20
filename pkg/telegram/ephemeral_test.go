package telegram

import (
	"context"
	"testing"
	"time"

	"github.com/gotd/td/tg"
)

// Mientras hay una pulsación de botón esperando, el efímero debe entregarse a
// quien espera y no a la escucha, que si no duplicaría la descarga.
func TestEphemeralWaiterReceivesAndBypassesListener(t *testing.T) {
	listenerCalls := 0
	cm := &ClientManager{
		onEphemeralMessage: func(_ context.Context, _ tg.Entities, _ *tg.EphemeralMessage) error {
			listenerCalls++
			return nil
		},
	}

	updates, cancel := cm.SubscribeEphemeralUpdates()
	msg := &tg.EphemeralMessage{ID: 42, Message: "visible solo para ti"}
	if err := cm.dispatchIncomingEphemeralMessage(context.Background(), tg.Entities{}, msg); err != nil {
		t.Fatalf("dispatch devolvió error: %v", err)
	}
	if listenerCalls != 0 {
		t.Fatalf("la escucha no debe recibir el efímero mientras hay espera activa: %d llamadas", listenerCalls)
	}
	select {
	case update := <-updates:
		if update.Message != msg {
			t.Fatalf("mensaje inesperado en la espera: %+v", update.Message)
		}
	case <-time.After(time.Second):
		t.Fatal("la espera no recibió el mensaje efímero")
	}

	// Cancelar es idempotente y devuelve el efímero a la escucha.
	cancel()
	cancel()
	if err := cm.dispatchIncomingEphemeralMessage(context.Background(), tg.Entities{}, msg); err != nil {
		t.Fatalf("dispatch tras cancelar devolvió error: %v", err)
	}
	if listenerCalls != 1 {
		t.Fatalf("tras cancelar, la escucha debe recibir el efímero: %d llamadas", listenerCalls)
	}
}

// Una suscripción nueva reemplaza a la anterior y cancelar la vieja no debe
// desregistrar a la nueva.
func TestEphemeralWaiterReplacement(t *testing.T) {
	cm := &ClientManager{}
	first, cancelFirst := cm.SubscribeEphemeralUpdates()
	second, cancelSecond := cm.SubscribeEphemeralUpdates()
	defer cancelSecond()

	msg := &tg.EphemeralMessage{ID: 7}
	if !cm.deliverToEphemeralWaiter(tg.Entities{}, msg) {
		t.Fatal("deliverToEphemeralWaiter debe reclamar el mensaje con la espera nueva")
	}
	select {
	case update := <-second:
		if update.Message != msg {
			t.Fatalf("mensaje inesperado: %+v", update.Message)
		}
	case <-time.After(time.Second):
		t.Fatal("la segunda espera no recibió el mensaje")
	}

	cancelFirst()
	if !cm.deliverToEphemeralWaiter(tg.Entities{}, msg) {
		t.Fatal("cancelar la primera espera no debe desregistrar la segunda")
	}
	select {
	case <-first:
		t.Fatal("la primera espera cancelada no debe recibir mensajes")
	default:
	}
	select {
	case <-second:
	default:
		t.Fatal("la segunda espera debe seguir activa")
	}

	cancelSecond()
	if cm.deliverToEphemeralWaiter(tg.Entities{}, msg) {
		t.Fatal("sin suscripción activa no se debe reclamar el mensaje")
	}
}
