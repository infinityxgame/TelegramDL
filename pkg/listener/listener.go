package listener

import (
	"context"
	"errors"
	"fmt"
	"log"
	"os"
	"path/filepath"
	"sort"
	"strconv"
	"strings"
	"sync"
	"time"

	"github.com/gotd/td/tg"

	"tgdown/pkg/config"
	"tgdown/pkg/downloader"
	"tgdown/pkg/i18n"
	"tgdown/pkg/logbus"
	"tgdown/pkg/storage"
	"tgdown/pkg/telegram"
)

type ListenerItem struct {
	ID        string `json:"id"`
	MessageID int64  `json:"message_id"`
	ChatID    int64  `json:"chat_id"`
	ChatName  string `json:"chat_name"`
	GroupName string `json:"group_name,omitempty"`
	TopicID   int64  `json:"topic_id,omitempty"`
	TopicName string `json:"topic_name,omitempty"`
	// SubFolder es la carpeta de destino de este archivo, relativa a la carpeta
	// de descargas. Viaja con el elemento para que descargarlo desde la bandeja
	// acabe en el mismo sitio que si se hubiera bajado solo.
	SubFolder        string `json:"sub_folder,omitempty"`
	FileName         string `json:"file_name"`
	CaptionFileName  string `json:"caption_file_name,omitempty"`
	OriginalFileName string `json:"original_file_name,omitempty"`
	Kind             string `json:"kind"`
	TotalStr         string `json:"total_str"`
	// TotalBytes viaja con el elemento para que, al descargarlo desde la
	// bandeja, la tarea entre en cola con el tamaño ya conocido, igual que las
	// descargas automáticas. Sin él, el motor creía que faltaban los metadatos
	// y los volvía a pedir a Telegram, pisando el nombre elegido por el usuario.
	TotalBytes int64   `json:"total_bytes,omitempty"`
	Status     string  `json:"status"` // "available"
	UpdatedAt  float64 `json:"updated_at"`
	CreatedAt  float64 `json:"created_at"`
}

type ListenerStateListener func(item ListenerItem)

type ListenerEngine struct {
	clientMgr *telegram.ClientManager
	storage   *storage.Storage
	engine    *downloader.Engine

	mu     sync.RWMutex
	config config.Config
	items  map[string]*ListenerItem
	// chatMap agrupa por ID de chat todas sus entradas de escucha: la del grupo
	// entero y/o una por cada tema vigilado.
	chatMap        map[int64][]config.ListenerChat
	topicNameTries map[string]bool
	stateListeners []ListenerStateListener
}

func NewListenerEngine(cm *telegram.ClientManager, st *storage.Storage, eng *downloader.Engine, cfg config.Config) *ListenerEngine {
	cfg = config.NormalizeConfig(cfg)
	le := &ListenerEngine{
		clientMgr:      cm,
		storage:        st,
		engine:         eng,
		config:         cfg,
		items:          make(map[string]*ListenerItem),
		chatMap:        make(map[int64][]config.ListenerChat),
		topicNameTries: make(map[string]bool),
	}

	le.updateChatMap(cfg)

	// Cargar items de escucha existentes desde SQLite (source='listener')
	if st != nil {
		if saved, err := st.LoadDownloads(""); err == nil {
			for id, d := range saved {
				if d.Source == "listener" && (d.Status == "available" || d.Status == "cancelled") {
					// Al reiniciar no sabemos de qué tema venía cada archivo: solo
					// se puede afinar cuando el grupo tiene una única entrada
					// vigilada. Con varias, se muestra el nombre del grupo.
					chatName := strconv.FormatInt(d.ChatID, 10)
					groupName := ""
					if entries := le.chatMap[d.ChatID]; len(entries) > 0 {
						groupName = entries[0].GroupName()
						chatName = groupName
						if len(entries) == 1 {
							chatName = entries[0].DisplayName()
						}
					}
					le.items[id] = &ListenerItem{
						ID:               d.ID,
						MessageID:        d.MessageID,
						ChatID:           d.ChatID,
						ChatName:         chatName,
						GroupName:        groupName,
						SubFolder:        d.SubFolder,
						FileName:         d.FileName,
						CaptionFileName:  d.CaptionFileName,
						OriginalFileName: d.OriginalFileName,
						Kind:             d.Kind,
						TotalStr:         d.TotalStr,
						TotalBytes:       d.TotalBytes,
						Status:           d.Status,
						UpdatedAt:        d.UpdatedAt,
						CreatedAt:        d.CreatedAt,
					}
				}
			}
		}
	}

	// Conectar callback genérico en ClientManager
	if cm != nil {
		cm.SetMessageCallback(le.HandleMessage)
		// Los mensajes visibles solo para esta cuenta llegan por su propio
		// update y no aparecen al consultar el historial.
		cm.SetEphemeralMessageCallback(le.HandleEphemeralMessage)
	}
	if eng != nil {
		// Mantener la bandeja de multimedia sincronizada con el motor real de
		// descargas después de pulsar "Descargar".
		eng.OnStateChange(func(download storage.DownloadItem) {
			if download.Source != "listener" {
				return
			}
			le.mu.Lock()
			item, exists := le.items[download.ID]
			if exists {
				item.Status = download.Status
				item.UpdatedAt = download.UpdatedAt
				if download.FileName != "" {
					item.FileName = download.FileName
				}
				cp := *item
				le.mu.Unlock()
				le.notifyState(cp)
				return
			}
			le.mu.Unlock()
		})
	}

	return le
}

func (le *ListenerEngine) OnStateChange(listener ListenerStateListener) {
	le.mu.Lock()
	defer le.mu.Unlock()
	le.stateListeners = append(le.stateListeners, listener)
}

func (le *ListenerEngine) notifyState(item ListenerItem) {
	le.mu.RLock()
	listeners := append([]ListenerStateListener(nil), le.stateListeners...)
	le.mu.RUnlock()

	for _, l := range listeners {
		func(listener ListenerStateListener) {
			defer func() { _ = recover() }()
			listener(item)
		}(l)
	}
}

func (le *ListenerEngine) updateChatMap(cfg config.Config) {
	le.chatMap = make(map[int64][]config.ListenerChat)
	for _, c := range cfg.ListenerChats {
		le.chatMap[c.ID] = append(le.chatMap[c.ID], c)
	}
}

func (le *ListenerEngine) UpdateConfig(cfg config.Config) {
	le.mu.Lock()
	defer le.mu.Unlock()
	le.config = config.NormalizeConfig(cfg)
	le.updateChatMap(le.config)
	// El detalle de qué cambió lo registra el servidor (logListenerConfigChanges)
	// con una línea por chat; volcar aquí el mapa entero solo llenaba el registro.
	logbus.Debug(logbus.CatListener,
		i18n.T("listener.configApplied",
			le.config.ListenerEnabled, len(le.chatMap)), "")
}

// chatIDCandidates enumera las formas en que un mismo chat puede estar anotado
// en la configuración: el ID canónico y, para canales, también el ID interno
// con y sin signo.
func chatIDCandidates(peerID int64, rawChannelID int64) []int64 {
	candidates := []int64{peerID}
	if rawChannelID != 0 {
		candidates = append(candidates, rawChannelID, -rawChannelID)
		if canonical, err := strconv.ParseInt(fmt.Sprintf("-100%d", rawChannelID), 10, 64); err == nil && canonical != peerID {
			candidates = append(candidates, canonical)
		}
	}
	return candidates
}

// topicMatches compara el tema configurado con el que trae el mensaje. En un
// grupo con temas, los mensajes del tema «General» llegan sin cabecera de tema,
// así que un 0 se interpreta como ese tema (el número 1).
func topicMatches(configured, msgTopicID int64) bool {
	if msgTopicID <= 0 {
		msgTopicID = config.GeneralTopicID
	}
	return configured == msgTopicID
}

// messageTopicID extrae de un mensaje el tema del foro al que pertenece.
// Devuelve 0 cuando el mensaje no está en un tema (grupo normal o tema
// «General», que Telegram no marca).
func messageTopicID(msg *tg.Message) int64 {
	if msg == nil {
		return 0
	}
	header, ok := msg.ReplyTo.(*tg.MessageReplyHeader)
	if !ok || header == nil {
		return 0
	}
	// Sin esta marca no estamos ante un tema, sino ante una respuesta normal:
	// tomar su reply_to_msg_id como tema haría que cualquier respuesta pareciera
	// pertenecer a un tema inexistente.
	if !header.ForumTopic {
		return 0
	}
	// Al responder dentro de un tema, reply_to_top_id apunta al tema y
	// reply_to_msg_id al mensaje concreto. Cuando se escribe directamente en el
	// tema, solo viene reply_to_msg_id y ese es el tema.
	if topID, ok := header.GetReplyToTopID(); ok && topID != 0 {
		return int64(topID)
	}
	if msgID, ok := header.GetReplyToMsgID(); ok && msgID != 0 {
		return int64(msgID)
	}
	return 0
}

// matchChat busca la entrada de escucha que corresponde a un mensaje. Gana
// siempre la entrada más específica: si el grupo tiene vigilado ese tema
// concreto se usa esa, y solo si no hay ninguna se recurre a la entrada del
// grupo entero. Un grupo vigilado únicamente por temas ignora todo lo que
// llegue por temas distintos.
func (le *ListenerEngine) matchChat(peerID, rawChannelID, msgTopicID int64) (config.ListenerChat, bool) {
	var fallback config.ListenerChat
	haveFallback := false

	for _, candidate := range chatIDCandidates(peerID, rawChannelID) {
		entries, ok := le.chatMap[candidate]
		if !ok {
			continue
		}
		for _, chat := range entries {
			if chat.HasTopic() {
				if topicMatches(chat.Topic(), msgTopicID) {
					return chat, true
				}
				continue
			}
			if !haveFallback {
				fallback = chat
				haveFallback = true
			}
		}
	}

	return fallback, haveFallback
}

func entityChatName(entities tg.Entities, peerID, rawChannelID int64) string {
	if rawChannelID != 0 {
		if ch, ok := entities.Channels[rawChannelID]; ok && strings.TrimSpace(ch.Title) != "" {
			return strings.TrimSpace(ch.Title)
		}
	}

	if chatID := -peerID; peerID < 0 && !strings.HasPrefix(strconv.FormatInt(peerID, 10), "-100") {
		if chat, ok := entities.Chats[chatID]; ok && strings.TrimSpace(chat.Title) != "" {
			return strings.TrimSpace(chat.Title)
		}
	}

	if peerID > 0 {
		if user, ok := entities.Users[peerID]; ok {
			name := strings.TrimSpace(user.FirstName + " " + user.LastName)
			if name == "" {
				name = strings.TrimSpace(user.Username)
			}
			return name
		}
	}

	return ""
}

// carpetaDeChat devuelve la subcarpeta donde van los archivos de esta entrada
// de escucha, relativa a la carpeta de descargas, y cadena vacía si el reparto
// por chat está apagado.
//
// La carpeta se calcula una sola vez y se guarda en la configuración del chat.
// A partir de ahí es fija: si el canal se renombra en Telegram, sus archivos
// siguen cayendo todos en la misma carpeta en vez de repartirse en dos.
func (le *ListenerEngine) chatFolder(chatCfg config.ListenerChat) string {
	le.mu.Lock()

	if !le.config.OrganizeByChat {
		le.mu.Unlock()
		return ""
	}

	key := chatCfg.Key()
	var entry *config.ListenerChat
	for i := range le.config.ListenerChats {
		if le.config.ListenerChats[i].Key() == key {
			entry = &le.config.ListenerChats[i]
			break
		}
	}

	// El chat dejó de estar configurado entre que llegó el mensaje y esta
	// llamada: se calcula la carpeta al vuelo y no se guarda nada.
	if entry == nil {
		le.mu.Unlock()
		return dynamicFolder(chatCfg)
	}

	changed := false
	if strings.TrimSpace(entry.Folder) == "" {
		entry.Folder = le.freeGroupFolder(chatCfg)
		changed = true
	}
	if entry.HasTopic() && strings.TrimSpace(entry.TopicFolder) == "" {
		entry.TopicFolder = le.freeTopicFolder(*entry)
		changed = true
	}

	path := entry.RelativeFolder()
	if changed {
		le.updateChatMap(le.config)
	}
	cfg := le.config
	le.mu.Unlock()

	if changed && le.storage != nil {
		go func() {
			if err := le.storage.SaveConfig(cfg); err != nil {
				log.Printf("[LISTENER] %s", i18n.T("listener.saveFolderError", err))
			}
		}()
	}

	return path
}

// freeGroupFolder elige el nombre de carpeta del grupo. Se llama con le.mu
// tomado.
func (le *ListenerEngine) freeGroupFolder(chatCfg config.ListenerChat) string {
	// El grupo entero y cada uno de sus temas son entradas distintas, pero
	// comparten la carpeta del grupo: si otra entrada del mismo chat ya tiene
	// una, se reusa.
	for _, other := range le.config.ListenerChats {
		if other.ID == chatCfg.ID && strings.TrimSpace(other.Folder) != "" {
			return other.Folder
		}
	}

	name := strings.TrimSpace(chatCfg.Name)
	if isNumericOnly(name) {
		// Todavía no sabemos el título del chat: lo que hay es su propio ID.
		return downloader.FolderByID(chatCfg.ID)
	}

	folder := downloader.ChatFolderName(name, chatCfg.ID)
	for _, other := range le.config.ListenerChats {
		if other.ID == chatCfg.ID {
			continue
		}
		if strings.EqualFold(strings.TrimSpace(other.Folder), folder) {
			// Dos chats distintos con el mismo título: al segundo se le pone su
			// ID detrás para que no compartan destino.
			return downloader.FolderNameWithID(folder, chatCfg.ID)
		}
	}
	return folder
}

// freeTopicFolder elige el nombre de la subcarpeta del tema, que cuelga de
// la del grupo. Se llama con le.mu tomado.
func (le *ListenerEngine) freeTopicFolder(entry config.ListenerChat) string {
	folder := downloader.TopicFolderName(entry.TopicLabel(), entry.Topic())
	for _, other := range le.config.ListenerChats {
		if other.ID != entry.ID || other.Topic() == entry.Topic() {
			continue
		}
		if strings.EqualFold(strings.TrimSpace(other.TopicFolder), folder) {
			// «tema_<id>» sí es único dentro del grupo.
			return downloader.TopicFolderName("", entry.Topic())
		}
	}
	return folder
}

// dynamicFolder calcula la carpeta sin mirar ni tocar la configuración.
func dynamicFolder(chatCfg config.ListenerChat) string {
	name := strings.TrimSpace(chatCfg.Name)
	var folder string
	if isNumericOnly(name) {
		folder = downloader.FolderByID(chatCfg.ID)
	} else {
		folder = downloader.ChatFolderName(name, chatCfg.ID)
	}
	if chatCfg.HasTopic() {
		return filepath.Join(folder, downloader.TopicFolderName(chatCfg.TopicLabel(), chatCfg.Topic()))
	}
	return folder
}

// isNumericOnly indica si el «título» del chat es en realidad su ID, que es lo
// que se guarda mientras Telegram no nos haya dicho cómo se llama.
func isNumericOnly(name string) bool {
	name = strings.TrimSpace(strings.TrimPrefix(strings.TrimSpace(name), "-"))
	if name == "" {
		return true
	}
	for _, r := range name {
		if r < '0' || r > '9' {
			return false
		}
	}
	return true
}

// prepareFolder crea la carpeta de destino y deja dentro, la primera vez, un
// «_nombre.txt» con el título real del chat. Es lo que permite reconocer una
// carpeta «chat_1001234…» desde el Explorador sin abrir el programa.
func (le *ListenerEngine) prepareFolder(sub string, chatCfg config.ListenerChat) {
	if strings.TrimSpace(sub) == "" {
		return
	}

	le.mu.RLock()
	base := le.config.DownloadFolder
	le.mu.RUnlock()
	if strings.TrimSpace(base) == "" {
		return
	}

	sub = downloader.SafeRelativePath(sub)
	if sub == "" {
		return
	}

	fullPath := filepath.Join(base, sub)
	if err := os.MkdirAll(fullPath, 0o755); err != nil {
		log.Printf("[LISTENER] %s", i18n.T("listener.mkdirError", fullPath, err))
		return
	}

	notice := filepath.Join(fullPath, "_nombre.txt")
	if _, err := os.Stat(notice); err == nil {
		return
	}
	content := downloader.ChatFolderText(chatCfg.GroupName(), chatCfg.ID, chatCfg.TopicLabel())
	if err := os.WriteFile(notice, []byte(content), 0o644); err != nil {
		log.Printf("[LISTENER] %s", i18n.T("listener.writeFileError", notice, err))
	}
}

func (le *ListenerEngine) rememberChatName(peerID, rawChannelID int64, name string) {
	name = strings.TrimSpace(name)
	if name == "" {
		return
	}

	le.mu.Lock()
	updated := false
	for i := range le.config.ListenerChats {
		chat := &le.config.ListenerChats[i]
		if chat.ID == peerID || (rawChannelID != 0 && chat.ID == rawChannelID) {
			if chat.Name != name {
				chat.Name = name
				updated = true
			}
		}
	}
	if updated {
		le.updateChatMap(le.config)
	}
	cfg := le.config
	le.mu.Unlock()

	// Alimentamos siempre la caché de títulos: es la que permite que el registro
	// muestre el nombre del chat en vez de su ID.
	if le.clientMgr != nil {
		le.clientMgr.RememberChatName(peerID, name)
	}

	if updated && le.storage != nil {
		go func() {
			if err := le.storage.SaveConfig(cfg); err != nil {
				log.Printf("[LISTENER] %s", i18n.T("common.saveConfigError", err))
			}
		}()
	}
}

// ensureTopicName pregunta a Telegram el título de un tema vigilado cuando la
// configuración todavía no lo tiene, y lo guarda. Se intenta una sola vez por
// tema y en segundo plano, para no retrasar el manejo del mensaje que lo
// disparó ni repetir la consulta con cada archivo que llegue.
func (le *ListenerEngine) ensureTopicName(ctx context.Context, chat config.ListenerChat) {
	if !chat.HasTopic() || le.clientMgr == nil {
		return
	}

	key := chat.Key()
	le.mu.Lock()
	if le.topicNameTries == nil {
		le.topicNameTries = make(map[string]bool)
	}
	if le.topicNameTries[key] {
		le.mu.Unlock()
		return
	}
	le.topicNameTries[key] = true
	le.mu.Unlock()

	chatID := chat.ID
	topicID := chat.Topic()
	go func() {
		// El contexto del mensaje se cancela en cuanto se atiende; para una
		// consulta que va por libre hace falta uno propio.
		reqCtx, cancel := context.WithTimeout(context.WithoutCancel(ctx), 20*time.Second)
		defer cancel()

		name, err := le.ResolveTopicName(reqCtx, chatID, topicID)
		if err != nil || strings.TrimSpace(name) == "" {
			return
		}
		le.rememberTopicName(chatID, topicID, name)
	}()
}

// rememberTopicName guarda el título de un tema en la configuración y lo
// persiste, igual que se hace con el nombre del grupo.
func (le *ListenerEngine) rememberTopicName(chatID, topicID int64, name string) {
	name = strings.TrimSpace(name)
	if name == "" || topicID <= 0 {
		return
	}

	le.mu.Lock()
	updated := false
	for i := range le.config.ListenerChats {
		chat := &le.config.ListenerChats[i]
		if chat.ID == chatID && chat.Topic() == topicID && chat.TopicName != name {
			chat.TopicName = name
			updated = true
		}
	}
	if updated {
		le.updateChatMap(le.config)
	}
	cfg := le.config
	le.mu.Unlock()

	if updated && le.storage != nil {
		if err := le.storage.SaveConfig(cfg); err != nil {
			log.Printf("[LISTENER] %s", i18n.T("common.saveConfigError", err))
		}
	}
}

// ChatName devuelve el nombre configurado de un chat vigilado, o cadena vacía
// si ese chat no está en la lista de escucha. Es el nombre del grupo, sin el
// tema: quien lo usa (el registro de actividad) solo conoce el ID del chat.
func (le *ListenerEngine) ChatName(chatID int64) string {
	le.mu.RLock()
	defer le.mu.RUnlock()
	for _, chat := range le.chatMap[chatID] {
		name := strings.TrimSpace(chat.Name)
		if name != "" && name != strconv.FormatInt(chatID, 10) {
			return name
		}
	}
	return ""
}

func (le *ListenerEngine) GetItems() []ListenerItem {
	le.mu.RLock()
	defer le.mu.RUnlock()

	res := make([]ListenerItem, 0, len(le.items))
	for _, item := range le.items {
		res = append(res, *item)
	}
	// Orden cronológico de llegada: el primero que llega se muestra primero y
	// los nuevos se van añadiendo debajo. Si dos archivos comparten marca de
	// tiempo (llegan en el mismo instante), se desempata por el ID de mensaje,
	// que Telegram asigna de forma creciente dentro de cada chat.
	sort.SliceStable(res, func(i, j int) bool {
		if res[i].CreatedAt != res[j].CreatedAt {
			return res[i].CreatedAt < res[j].CreatedAt
		}
		if res[i].ChatID == res[j].ChatID && res[i].MessageID != res[j].MessageID {
			return res[i].MessageID < res[j].MessageID
		}
		return res[i].ID < res[j].ID
	})
	return res
}

func (le *ListenerEngine) HandleMessage(ctx context.Context, entities tg.Entities, msg *tg.Message) error {
	return le.handleMessage(ctx, entities, msg, 0)
}

// HandleEphemeralMessage atiende los mensajes visibles solo para esta cuenta:
// por ejemplo la respuesta privada de un bot al pulsar un botón dentro de un
// mensaje de canal. Telegram no los guarda en el historial, así que hay que
// quedarse con ellos en cuanto llegan en el update.
func (le *ListenerEngine) HandleEphemeralMessage(ctx context.Context, entities tg.Entities, eph *tg.EphemeralMessage) error {
	if eph == nil {
		return nil
	}
	return le.handleMessage(ctx, entities, downloader.MessageFromEphemeral(eph), eph.ID)
}

// handleMessage procesa un mensaje de chat o canal. ephemeralID es 0 para los
// mensajes normales y el ID efímero cuando el mensaje llegó por un update de
// mensaje visible solo para esta cuenta.
func (le *ListenerEngine) handleMessage(ctx context.Context, entities tg.Entities, msg *tg.Message, ephemeralID int) error {
	le.mu.RLock()
	enabled := le.config.ListenerEnabled
	le.mu.RUnlock()

	if msg == nil {
		return nil
	}

	// Obtener únicamente el ID del chat que contiene el mensaje.
	// El remitente no debe usarse para decidir si el chat está vigilado:
	// un usuario puede publicar en grupos o canales no configurados.
	var peerID int64
	var rawChannelID int64
	switch p := msg.PeerID.(type) {
	case *tg.PeerChannel:
		peerID, _ = strconv.ParseInt(fmt.Sprintf("-100%d", p.ChannelID), 10, 64)
		rawChannelID = p.ChannelID
	case *tg.PeerChat:
		peerID = -p.ChatID
	case *tg.PeerUser:
		peerID = p.UserID
	}

	if !enabled {
		return nil
	}

	// El tema al que pertenece el mensaje decide si nos interesa: un grupo
	// vigilado por temas solo acepta los suyos.
	msgTopicID := messageTopicID(msg)

	le.mu.RLock()
	chatCfg, watched := le.matchChat(peerID, rawChannelID, msgTopicID)
	le.mu.RUnlock()

	if !watched {
		return nil
	}

	if msg.Out && !chatCfg.ListenSelf {
		return nil
	}

	if actualName := entityChatName(entities, peerID, rawChannelID); actualName != "" {
		chatCfg.Name = actualName
		le.rememberChatName(peerID, rawChannelID, actualName)
	}
	if chatCfg.Name == "" {
		chatCfg.Name = strconv.FormatInt(peerID, 10)
	}

	// Si el tema se configuró sin nombre (por ejemplo pegando un enlace), se
	// pregunta a Telegram una sola vez y se guarda para los siguientes archivos.
	if chatCfg.HasTopic() && strings.TrimSpace(chatCfg.TopicName) == "" {
		le.ensureTopicName(ctx, chatCfg)
	}

	// Nombre del tema seguido del nombre del grupo, para saber de dónde viene.
	chatName := chatCfg.DisplayName()

	// Un mensaje sin multimedia (texto, encuesta, servicio...) simplemente no
	// interesa a la escucha: no se registra nada para no llenar el log.
	mediaInfo := downloader.ExtractMediaInfo(msg)
	if mediaInfo == nil {
		return nil
	}

	// Filtros por tipo de medio. Cuando un archivo se descarta por filtro sí se
	// deja constancia (en nivel detalle), porque explica por qué no apareció.
	allowed := true
	switch mediaInfo.Kind {
	case downloader.KindPhoto:
		allowed = chatCfg.FPhotos
	case downloader.KindVideo:
		allowed = chatCfg.FVideos
	case downloader.KindSong:
		allowed = chatCfg.FAudios
	case downloader.KindSticker:
		allowed = chatCfg.FStickers
	case downloader.KindFile:
		allowed = chatCfg.FDocs
	}
	if !allowed {
		logbus.Debug(logbus.CatListener,
			i18n.T("listener.filteredOut", mediaInfo.FileName),
			i18n.T("listener.filteredOutDetail", chatName, msg.ID, mediaInfo.Kind))
		return nil
	}

	// Subcarpeta de destino. Vacía cuando el reparto por chat está apagado, y
	// entonces el archivo cae en la carpeta de descargas de siempre.
	subFolder := le.chatFolder(chatCfg)

	itemID := fmt.Sprintf("listener:%d:%d", peerID, msg.ID)
	if ephemeralID != 0 {
		// Los efímeros tienen su propia numeración: el prefijo evita que su ID
		// se confunda con el de un mensaje normal del mismo chat.
		itemID = fmt.Sprintf("%s%d:%d", storage.EphemeralItemIDPrefix, peerID, ephemeralID)
	}
	// Mayor precisión para evitar colisiones cuando llegan varios archivos en
	// el mismo segundo: así la bandeja conserva el orden real de llegada.
	now := float64(time.Now().UnixNano()) / 1e9

	// Seleccionar el nombre inicial según el modo configurado
	initialFileName := mediaInfo.FileName
	if chatCfg.NameMode == "caption" && mediaInfo.CaptionFileName != "" {
		initialFileName = mediaInfo.CaptionFileName
	} else if chatCfg.NameMode == "original" && mediaInfo.OriginalFileName != "" {
		initialFileName = mediaInfo.OriginalFileName
	}
	// Para "manual" (o fallback), se usa el nombre predeterminado

	dlItem := storage.DownloadItem{
		ID:               itemID,
		JobID:            fmt.Sprintf("listener:%d", peerID),
		MessageID:        int64(msg.ID),
		ChatID:           peerID,
		FileName:         initialFileName,
		CaptionFileName:  mediaInfo.CaptionFileName,
		OriginalFileName: mediaInfo.OriginalFileName,
		Status:           "available",
		Kind:             string(mediaInfo.Kind),
		TotalStr:         config.FormatBytes(float64(mediaInfo.FileSize)),
		TotalBytes:       mediaInfo.FileSize,
		SubFolder:        subFolder,
		Source:           "listener",
		CreatedAt:        now,
		UpdatedAt:        now,
	}

	// El mensaje efímero se guarda en la caché del motor antes de encolarlo o
	// dejarlo en la bandeja: Telegram no lo devuelve si se pide después por ID.
	if ephemeralID != 0 && le.engine != nil {
		le.engine.CacheMessage(itemID, msg)
	}

	if chatCfg.AutoDownload {
		// La carpeta se crea solo cuando el archivo va a bajarse de verdad: un
		// mensaje que se queda en la bandeja no deja carpetas vacías por ahí.
		go le.prepareFolder(subFolder, chatCfg)

		dlItem.Status = "queued"
		if le.storage != nil {
			if err := le.storage.SaveDownload(dlItem); err != nil {
				log.Printf("[LISTENER] %s", i18n.T("downloader.saveStateError", err))
			}
		}
		if le.engine != nil {
			le.engine.QueueItem(dlItem)
		}
	} else {
		if le.storage != nil {
			if err := le.storage.SaveDownload(dlItem); err != nil {
				log.Printf("[LISTENER] %s", i18n.T("downloader.saveStateError", err))
			}
		}
		item := &ListenerItem{
			ID:               itemID,
			MessageID:        int64(msg.ID),
			ChatID:           peerID,
			ChatName:         chatName,
			GroupName:        chatCfg.GroupName(),
			TopicID:          chatCfg.Topic(),
			TopicName:        chatCfg.TopicLabel(),
			SubFolder:        subFolder,
			FileName:         initialFileName,
			CaptionFileName:  mediaInfo.CaptionFileName,
			OriginalFileName: mediaInfo.OriginalFileName,
			Kind:             string(mediaInfo.Kind),
			TotalStr:         config.FormatBytes(float64(mediaInfo.FileSize)),
			TotalBytes:       mediaInfo.FileSize,
			Status:           "available",
			UpdatedAt:        now,
			CreatedAt:        now,
		}

		le.mu.Lock()
		le.items[itemID] = item
		// Copia dentro del candado: una vez el puntero está en el mapa, otro
		// goroutine (p. ej. UpdateItemFileName) puede escribir FileName mientras
		// notifyState lee el struct fuera del candado.
		cp := *item
		le.mu.Unlock()
		le.notifyState(cp)
	}

	return nil
}

func (le *ListenerEngine) DownloadItem(itemID string) error {
	le.mu.RLock()
	item, ok := le.items[itemID]
	if ok && item != nil {
		// No retirar el elemento de la bandeja hasta que el motor confirme que
		// aceptó la tarea. QueueItem devuelve una cadena vacía si la cola está
		// llena o si no pudo persistir el estado.
		cp := *item
		le.mu.RUnlock()

		if le.engine == nil {
			return errors.New(i18n.T("listener.engineUnavailable"))
		}

		now := float64(time.Now().UnixNano()) / 1e9
		created := cp.CreatedAt
		if created <= 0 {
			created = now
		}
		dlItem := storage.DownloadItem{
			ID:               cp.ID,
			JobID:            fmt.Sprintf("listener:%d", cp.ChatID),
			MessageID:        cp.MessageID,
			ChatID:           cp.ChatID,
			FileName:         cp.FileName,
			CaptionFileName:  cp.CaptionFileName,
			OriginalFileName: cp.OriginalFileName,
			Status:           "queued",
			Kind:             cp.Kind,
			TotalStr:         cp.TotalStr,
			TotalBytes:       cp.TotalBytes,
			SubFolder:        cp.SubFolder,
			Source:           "listener",
			CreatedAt:        created,
			UpdatedAt:        now,
		}

		queuedID := le.engine.QueueItem(dlItem)
		if queuedID == "" {
			return errors.New(i18n.T("listener.queueRejected"))
		}

		le.mu.Lock()
		if _, stillInTray := le.items[itemID]; stillInTray {
			delete(le.items, itemID)
		}
		le.mu.Unlock()

		log.Printf("[LISTENER] %s", i18n.T("listener.downloadFromTray", cp.FileName))
		go le.prepareFolder(cp.SubFolder, config.ListenerChat{
			ID:        cp.ChatID,
			Name:      cp.GroupName,
			TopicID:   config.TopicPointer(cp.TopicID),
			TopicName: cp.TopicName,
		})
		return nil
	}
	le.mu.RUnlock()

	// Recuperar un elemento persistido de la bandeja (por ejemplo, después de
	// reiniciar) siguiendo la misma confirmación de aceptación de la cola.
	if le.storage != nil {
		if saved, err := le.storage.LoadDownloads(""); err == nil {
			if dl, exists := saved[itemID]; exists && dl.Source == "listener" {
				if le.engine == nil {
					return errors.New(i18n.T("listener.engineUnavailable"))
				}
				dl.Status = "queued"
				if le.engine.QueueItem(dl) == "" {
					return errors.New(i18n.T("listener.queueRejected"))
				}
				log.Printf("[LISTENER] %s", i18n.T("listener.downloadFromTray", dl.FileName))
				return nil
			}
		}
	}

	return errors.New("media not found in listener")
}

func (le *ListenerEngine) RemoveItem(itemID string) {
	le.mu.Lock()
	item, ok := le.items[itemID]
	if ok {
		delete(le.items, itemID)
	}
	// Copia dentro del candado: fuera, UpdateItemFileName puede escribir
	// FileName mientras notifyState lee el struct.
	var cp ListenerItem
	if ok && item != nil {
		cp = *item
	}
	le.mu.Unlock()

	if le.storage != nil {
		if err := le.storage.DeleteDownload(itemID); err != nil {
			log.Printf("[LISTENER] %s", i18n.T("downloader.deleteDownloadError", err))
		}
		if err := le.storage.DeleteChunks(itemID); err != nil {
			log.Printf("[LISTENER] %s", i18n.T("downloader.deleteChunksError", err))
		}
	}
	if le.engine != nil {
		_ = le.engine.DeleteDownload(itemID, false)
	}

	if ok && item != nil {
		le.notifyState(cp)
	}
}

func (le *ListenerEngine) UpdateItemFileName(itemID string, newFileName string) error {
	le.mu.Lock()
	item, ok := le.items[itemID]
	if !ok {
		le.mu.Unlock()
		return fmt.Errorf(i18n.T("listener.itemNotFound"), itemID)
	}
	log.Printf("[LISTENER] %s", i18n.T("listener.nameChanged", item.FileName, newFileName))
	item.FileName = newFileName
	cp := *item
	le.mu.Unlock()

	// Actualizar en storage
	if le.storage != nil {
		if err := le.storage.UpdateDownloadFileName(itemID, newFileName); err != nil {
			return fmt.Errorf(i18n.T("listener.updateNameError"), err)
		}
	}

	le.notifyState(cp)
	return nil
}

func (le *ListenerEngine) ClearItems() {
	le.mu.Lock()
	ids := make([]string, 0, len(le.items))
	for id := range le.items {
		ids = append(ids, id)
	}
	le.items = make(map[string]*ListenerItem)
	le.mu.Unlock()

	for _, id := range ids {
		if le.storage != nil {
			if err := le.storage.DeleteDownload(id); err != nil {
				log.Printf("[LISTENER] %s", i18n.T("downloader.deleteDownloadError", err))
			}
			if err := le.storage.DeleteChunks(id); err != nil {
				log.Printf("[LISTENER] %s", i18n.T("downloader.deleteChunksError", err))
			}
		}
		if le.engine != nil {
			_ = le.engine.DeleteDownload(id, false)
		}
	}
	le.notifyState(ListenerItem{})
}

func (le *ListenerEngine) ReorderItems(ids []string) {
	le.mu.Lock()
	defer le.mu.Unlock()

	if len(ids) == 0 {
		return
	}

	var minCreated float64 = 0
	first := true
	for _, id := range ids {
		if item, ok := le.items[id]; ok {
			if first || item.CreatedAt < minCreated {
				minCreated = item.CreatedAt
				first = false
			}
		}
	}
	if minCreated <= 0 {
		minCreated = float64(time.Now().Unix()) - float64(len(ids)*10)
	}

	now := float64(time.Now().Unix())
	for i, id := range ids {
		if item, ok := le.items[id]; ok {
			newCreated := minCreated + float64(i)*0.01
			item.CreatedAt = newCreated
			item.UpdatedAt = now
			if le.storage != nil {
				_ = le.storage.UpdateDownloadCreatedAt(id, newCreated)
			}
		}
	}
}

type ResolvedChatInfo struct {
	ID       int64  `json:"id"`
	Name     string `json:"name"`
	Type     string `json:"type"`
	Username string `json:"username,omitempty"`
	// IsForum indica que el supergrupo tiene temas, así que el panel puede
	// ofrecer la lista de temas en lugar de vigilar el grupo entero.
	IsForum bool `json:"is_forum"`
}

// ForumTopicInfo es un tema de un grupo, tal y como lo necesita el panel para
// dejar elegir cuál vigilar.
type ForumTopicInfo struct {
	ID     int64  `json:"id"`
	Name   string `json:"name"`
	Closed bool   `json:"closed,omitempty"`
}

// ResolveChatIdentifier toma una cadena ingresada por el usuario (ID numérico, @username,
// username a secas, enlace t.me/c/..., enlace t.me/username...) y la resuelve al
// ID numérico canónico de Telegram y, opcionalmente, al ID de tema si el enlace lo incluye.
func (le *ListenerEngine) ResolveChatIdentifier(ctx context.Context, rawInput string) (int64, int64, error) {
	clean := strings.TrimSpace(rawInput)
	if clean == "" {
		return 0, 0, errors.New(i18n.T("server.invalidChatID"))
	}

	// 1. Probar si es directamente un ID numérico
	if id, err := strconv.ParseInt(clean, 10, 64); err == nil && id != 0 {
		return id, 0, nil
	}

	// 2. Normalizar enlaces t.me y telegram.me
	clean = strings.Replace(clean, "http://telegram.me/", "https://t.me/", 1)
	clean = strings.Replace(clean, "https://telegram.me/", "https://t.me/", 1)
	clean = strings.Replace(clean, "telegram.me/", "https://t.me/", 1)
	clean = strings.Replace(clean, "http://t.me/", "https://t.me/", 1)

	// 3. Caso enlace de canal/grupo privado: t.me/c/<channel_id>[/<topic_id>][/<msg_id>]
	if idx := strings.Index(clean, "t.me/c/"); idx != -1 {
		path := clean[idx+len("t.me/c/"):]
		parts := strings.Split(path, "/")
		if len(parts) >= 1 && parts[0] != "" {
			rawID, err := strconv.ParseInt(parts[0], 10, 64)
			if err == nil && rawID > 0 {
				canonicalID, _ := strconv.ParseInt(fmt.Sprintf("-100%d", rawID), 10, 64)
				var topicID int64
				if len(parts) >= 2 && parts[1] != "" {
					if parsedTopic, errTopic := strconv.ParseInt(parts[1], 10, 64); errTopic == nil && parsedTopic > 0 {
						topicID = parsedTopic
					}
				}
				return canonicalID, topicID, nil
			}
		}
	}

	// 4. Username o enlace público: @username, username, t.me/username, t.me/b/username, t.me/username/57...
	clean = strings.TrimPrefix(clean, "https://")
	clean = strings.TrimPrefix(clean, "t.me/b/")
	clean = strings.TrimPrefix(clean, "t.me/")
	clean = strings.TrimPrefix(clean, "@")

	parts := strings.Split(clean, "/")
	username := strings.TrimSpace(parts[0])
	if username == "" {
		return 0, 0, errors.New(i18n.T("server.invalidChatID"))
	}

	var topicID int64
	if len(parts) >= 2 && parts[1] != "" {
		if parsedTopic, errTopic := strconv.ParseInt(parts[1], 10, 64); errTopic == nil && parsedTopic > 0 {
			topicID = parsedTopic
		}
	}

	if le == nil || le.clientMgr == nil {
		return 0, 0, errors.New("client not connected")
	}

	chatID, err := le.clientMgr.ResolveUsername(ctx, username)
	if err != nil {
		return 0, 0, err
	}

	return chatID, topicID, nil
}

// ResolveChat consulta a Telegram los datos de un chat y, de paso, guarda su
// título en la caché del cliente para que el registro de actividad pueda
// mostrar nombres en lugar de IDs.
func (le *ListenerEngine) ResolveChat(ctx context.Context, chatID int64) (ResolvedChatInfo, error) {
	info, err := le.resolveChat(ctx, chatID)
	if le.clientMgr != nil && info.Name != "" && info.Name != strconv.FormatInt(chatID, 10) {
		le.clientMgr.RememberChatName(chatID, info.Name)
	}
	return info, err
}

func (le *ListenerEngine) resolveChat(ctx context.Context, chatID int64) (ResolvedChatInfo, error) {
	raw := le.clientMgr.RawClient()
	if raw == nil {
		return ResolvedChatInfo{ID: chatID, Name: strconv.FormatInt(chatID, 10), Type: "chat"}, errors.New("client not connected")
	}

	info := ResolvedChatInfo{
		ID:   chatID,
		Name: strconv.FormatInt(chatID, 10),
		Type: "chat",
	}

	// 1. Si es canal o supergrupo (-100...) o grupo básico
	if chatID < 0 {
		channelID := -chatID
		s := fmt.Sprintf("%d", chatID)
		isMegagroupOrChannel := strings.HasPrefix(s, "-100") && len(s) > 4
		if isMegagroupOrChannel {
			if parsed, err := strconv.ParseInt(s[4:], 10, 64); err == nil {
				channelID = parsed
			}
		}

		if isMegagroupOrChannel {
			accessHash, found := le.clientMgr.GetChannelAccessHash(channelID)
			if !found {
				_ = le.clientMgr.FetchDialogs(ctx)
				accessHash, _ = le.clientMgr.GetChannelAccessHash(channelID)
			}

			res, err := raw.ChannelsGetChannels(ctx, []tg.InputChannelClass{
				&tg.InputChannel{ChannelID: channelID, AccessHash: accessHash},
			})
			if err == nil {
				chats := res.GetChats()
				if len(chats) > 0 {
					if ch, ok := chats[0].(*tg.Channel); ok {
						info.Name = ch.Title
						info.Username = ch.Username
						info.IsForum = ch.Forum
						if ch.Megagroup {
							info.Type = "supergroup"
						} else {
							info.Type = "channel"
						}
						return info, nil
					}
				}
			}

			// Si Telegram aún no entregó el access hash del canal, la consulta
			// directa puede fallar aunque el canal sí esté en los diálogos del
			// usuario. Los diálogos incluyen el título y permiten resolverlo de
			// inmediato al añadirlo a la lista.
			if resDialogs, errDialogs := raw.MessagesGetDialogs(ctx, &tg.MessagesGetDialogsRequest{
				OffsetPeer: &tg.InputPeerEmpty{},
				Limit:      100,
			}); errDialogs == nil {
				var chats []tg.ChatClass
				switch dialogs := resDialogs.(type) {
				case *tg.MessagesDialogs:
					chats = dialogs.Chats
				case *tg.MessagesDialogsSlice:
					chats = dialogs.Chats
				}
				for _, chat := range chats {
					if ch, ok := chat.(*tg.Channel); ok && ch.ID == channelID {
						info.Name = ch.Title
						info.Username = ch.Username
						info.IsForum = ch.Forum
						if ch.Megagroup {
							info.Type = "supergroup"
						} else {
							info.Type = "channel"
						}
						return info, nil
					}
				}
			}
		} else {
			// Grupo básico
			res, err := raw.MessagesGetChats(ctx, []int64{-chatID})
			if err == nil {
				chats := res.GetChats()
				if len(chats) > 0 {
					if ch, ok := chats[0].(*tg.Chat); ok {
						info.Name = ch.Title
						info.Type = "group"
						return info, nil
					}
				}
			}
		}
	} else {
		// 2. ID positivo: Usuario o Bot (o ID de canal sin -100)
		accessHash, found := le.clientMgr.GetUserAccessHash(chatID)
		if !found {
			_ = le.clientMgr.FetchDialogs(ctx)
			accessHash, _ = le.clientMgr.GetUserAccessHash(chatID)
		}

		res, err := raw.UsersGetUsers(ctx, []tg.InputUserClass{
			&tg.InputUser{UserID: chatID, AccessHash: accessHash},
		})
		if err == nil && len(res) > 0 {
			if u, ok := res[0].(*tg.User); ok {
				name := strings.TrimSpace(u.FirstName + " " + u.LastName)
				if name == "" {
					name = u.Username
				}
				if name != "" {
					info.Name = name
				}
				info.Username = u.Username
				if u.Bot {
					info.Type = "bot"
				} else {
					info.Type = "user"
				}
				return info, nil
			}
		}

		// Probar si era un canal pasado sin -100
		accessHash, found = le.clientMgr.GetChannelAccessHash(chatID)
		if found {
			resCh, errCh := raw.ChannelsGetChannels(ctx, []tg.InputChannelClass{
				&tg.InputChannel{ChannelID: chatID, AccessHash: accessHash},
			})
			if errCh == nil && len(resCh.GetChats()) > 0 {
				if ch, ok := resCh.GetChats()[0].(*tg.Channel); ok {
					info.Name = ch.Title
					info.Username = ch.Username
					info.IsForum = ch.Forum
					if ch.Megagroup {
						info.Type = "supergroup"
					} else {
						info.Type = "channel"
					}
					return info, nil
				}
			}
		}
	}

	return info, nil
}

// inputPeer construye el peer de MTProto para un ID de chat canónico,
// recuperando el access hash de la caché del cliente (y refrescando los
// diálogos si todavía no lo tenemos).
func (le *ListenerEngine) inputPeer(ctx context.Context, chatID int64) (tg.InputPeerClass, error) {
	if le.clientMgr == nil || le.clientMgr.RawClient() == nil {
		return nil, errors.New("client not connected")
	}

	if chatID > 0 {
		accessHash, found := le.clientMgr.GetUserAccessHash(chatID)
		if !found {
			_ = le.clientMgr.FetchDialogs(ctx)
			accessHash, _ = le.clientMgr.GetUserAccessHash(chatID)
		}
		return &tg.InputPeerUser{UserID: chatID, AccessHash: accessHash}, nil
	}

	s := strconv.FormatInt(chatID, 10)
	if !strings.HasPrefix(s, "-100") || len(s) <= 4 {
		// Grupo básico: no admite temas, pero devolvemos un peer válido para que
		// quien llame decida qué hacer.
		return &tg.InputPeerChat{ChatID: -chatID}, nil
	}

	channelID, err := strconv.ParseInt(s[4:], 10, 64)
	if err != nil {
		return nil, fmt.Errorf(i18n.T("listener.invalidChannelID"), s)
	}
	accessHash, found := le.clientMgr.GetChannelAccessHash(channelID)
	if !found {
		_ = le.clientMgr.FetchDialogs(ctx)
		accessHash, _ = le.clientMgr.GetChannelAccessHash(channelID)
	}
	return &tg.InputPeerChannel{ChannelID: channelID, AccessHash: accessHash}, nil
}

// maxForumTopics acota cuántos temas se traen para el desplegable del panel.
// Un grupo con más temas que esto es rarísimo y paginar aquí solo complicaría
// la vista sin aportar nada.
const maxForumTopics = 200

// ResolveTopics devuelve los temas de un grupo con temas, para que el panel
// deje elegir cuál vigilar. Si el grupo no tiene temas, la lista viene vacía.
func (le *ListenerEngine) ResolveTopics(ctx context.Context, chatID int64) ([]ForumTopicInfo, error) {
	if le.clientMgr == nil {
		return nil, errors.New("client not connected")
	}
	raw := le.clientMgr.RawClient()
	if raw == nil {
		return nil, errors.New("client not connected")
	}

	peer, err := le.inputPeer(ctx, chatID)
	if err != nil {
		return nil, err
	}
	if _, isChannel := peer.(*tg.InputPeerChannel); !isChannel {
		return []ForumTopicInfo{}, nil
	}

	res, err := raw.MessagesGetForumTopics(ctx, &tg.MessagesGetForumTopicsRequest{
		Peer:  peer,
		Limit: maxForumTopics,
	})
	if err != nil {
		return nil, fmt.Errorf(i18n.T("listener.getTopicsError"), err)
	}

	topics := make([]ForumTopicInfo, 0, len(res.Topics))
	for _, t := range res.Topics {
		topic, ok := t.(*tg.ForumTopic)
		if !ok {
			continue
		}
		topics = append(topics, ForumTopicInfo{
			ID:     int64(topic.ID),
			Name:   strings.TrimSpace(topic.Title),
			Closed: topic.Closed,
		})
	}
	return topics, nil
}

// ResolveTopicName devuelve el título de un tema concreto.
func (le *ListenerEngine) ResolveTopicName(ctx context.Context, chatID, topicID int64) (string, error) {
	if le.clientMgr == nil {
		return "", errors.New("client not connected")
	}
	raw := le.clientMgr.RawClient()
	if raw == nil {
		return "", errors.New("client not connected")
	}
	if topicID <= 0 {
		return "", nil
	}

	peer, err := le.inputPeer(ctx, chatID)
	if err != nil {
		return "", err
	}
	if _, isChannel := peer.(*tg.InputPeerChannel); !isChannel {
		return "", nil
	}

	res, err := raw.MessagesGetForumTopicsByID(ctx, &tg.MessagesGetForumTopicsByIDRequest{
		Peer:   peer,
		Topics: []int{int(topicID)},
	})
	if err != nil {
		return "", fmt.Errorf(i18n.T("listener.getTopicError"), topicID, err)
	}

	for _, t := range res.Topics {
		if topic, ok := t.(*tg.ForumTopic); ok && int64(topic.ID) == topicID {
			return strings.TrimSpace(topic.Title), nil
		}
	}
	return "", fmt.Errorf(i18n.T("listener.topicNotExist"), topicID)
}
