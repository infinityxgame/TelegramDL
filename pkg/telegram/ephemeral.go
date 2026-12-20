package telegram

import (
	"log"
	"sync"

	"github.com/gotd/td/tg"

	"tgdown/pkg/i18n"
)

// EphemeralUpdate es un mensaje visible solo para esta cuenta tal y como llega
// en el update de Telegram, junto con las entidades que lo acompañan.
type EphemeralUpdate struct {
	Entities tg.Entities
	Message  *tg.EphemeralMessage
}

// SubscribeEphemeralUpdates acapara los mensajes efímeros que lleguen a partir
// de ahora para una pulsación de botón puntual. Mientras la suscripción esté
// activa, esos mensajes no se entregan a la escucha: Telegram los manda solo a
// la sesión que pulsó el botón y entregarlos a ambos lados duplicaría la
// descarga. La función devuelta cancela la suscripción y es idempotente.
func (cm *ClientManager) SubscribeEphemeralUpdates() (<-chan EphemeralUpdate, func()) {
	updates := make(chan EphemeralUpdate, 16)
	cm.ephemeralMu.Lock()
	cm.ephemeralWaiter = updates
	cm.ephemeralMu.Unlock()

	var once sync.Once
	cancel := func() {
		once.Do(func() {
			cm.ephemeralMu.Lock()
			if cm.ephemeralWaiter == updates {
				cm.ephemeralWaiter = nil
			}
			cm.ephemeralMu.Unlock()
		})
	}
	return updates, cancel
}

// deliverToEphemeralWaiter entrega el efímero a la suscripción activa, si la
// hay. Devuelve true cuando lo ha reclamado para que el llamador no lo pase
// también a la escucha. El envío no bloquea el dispatcher de updates.
func (cm *ClientManager) deliverToEphemeralWaiter(entities tg.Entities, msg *tg.EphemeralMessage) bool {
	cm.ephemeralMu.Lock()
	waiter := cm.ephemeralWaiter
	if waiter != nil {
		select {
		case waiter <- EphemeralUpdate{Entities: entities, Message: msg}:
		default:
			log.Printf("[TELEGRAM] %s", i18n.T("callback.waiterOverflow"))
		}
	}
	cm.ephemeralMu.Unlock()
	return waiter != nil
}
