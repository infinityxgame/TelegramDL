package listener

import (
	"context"
	"testing"

	"github.com/gotd/td/tg"

	"tgdown/pkg/config"
	"tgdown/pkg/storage"
)

// Un mensaje efímero (visible solo para la cuenta) de un canal vigilado debe
// aparecer en la bandeja con un ID propio, sin confundirse con el mensaje
// normal que tenga el mismo número.
func TestHandleEphemeralMessageCreatesTrayItem(t *testing.T) {
	le := newEngineWithChats(config.ListenerChat{
		ID:      -1002121902112,
		Name:    "Canal",
		FVideos: true,
	})

	eph := &tg.EphemeralMessage{
		ID:     5,
		PeerID: &tg.PeerChannel{ChannelID: 2121902112},
		Media: &tg.MessageMediaDocument{
			Document: &tg.Document{
				MimeType: "video/mp4",
				Size:     2048,
				Attributes: []tg.DocumentAttributeClass{
					&tg.DocumentAttributeFilename{FileName: "clip.mp4"},
				},
			},
		},
	}

	if err := le.HandleEphemeralMessage(context.Background(), tg.Entities{}, eph); err != nil {
		t.Fatalf("HandleEphemeralMessage devolvió error: %v", err)
	}

	items := le.GetItems()
	if len(items) != 1 {
		t.Fatalf("la bandeja tiene %d elementos, want 1", len(items))
	}
	item := items[0]
	wantID := storage.EphemeralItemIDPrefix + "-1002121902112:5"
	if item.ID != wantID {
		t.Fatalf("ID = %q, want %q", item.ID, wantID)
	}
	if item.ChatID != -1002121902112 || item.MessageID != 5 {
		t.Fatalf("chat/mensaje inesperados: %+v", item)
	}
	if item.Kind != "video" || item.FileName != "clip.mp4" {
		t.Fatalf("multimedia mal extraída: %+v", item)
	}
}

// Un efímero de un chat no vigilado no debe entrar en la bandeja.
func TestHandleEphemeralMessageIgnoresUnwatchedChat(t *testing.T) {
	le := newEngineWithChats(config.ListenerChat{
		ID:      -1002121902112,
		Name:    "Canal",
		FVideos: true,
	})

	eph := &tg.EphemeralMessage{
		ID:     6,
		PeerID: &tg.PeerChannel{ChannelID: 999999},
		Media: &tg.MessageMediaDocument{
			Document: &tg.Document{
				MimeType: "video/mp4",
				Size:     2048,
				Attributes: []tg.DocumentAttributeClass{
					&tg.DocumentAttributeFilename{FileName: "otro.mp4"},
				},
			},
		},
	}

	if err := le.HandleEphemeralMessage(context.Background(), tg.Entities{}, eph); err != nil {
		t.Fatalf("HandleEphemeralMessage devolvió error: %v", err)
	}
	if items := le.GetItems(); len(items) != 0 {
		t.Fatalf("la bandeja no debería recibir nada, tiene %d elementos", len(items))
	}
}
