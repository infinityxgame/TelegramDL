<script setup>
import {
  computed,
  nextTick,
  onMounted,
  onUnmounted,
  reactive,
  ref,
  watch
} from 'vue'
import ObsidianRoseShell from './components/ObsidianRoseShell.vue'
import DownloadsView from './views/DownloadsView.vue'
import DownloadsClassicView from './views/DownloadsClassicView.vue'
import ListenerView from './views/ListenerView.vue'
import ScannerView from './views/ScannerView.vue'
import LogsView from './views/LogsView.vue'
import SettingsView from './views/SettingsView.vue'
import ConfirmModal from './components/ConfirmModal.vue'
import AuthWizard from './components/AuthWizard.vue'
import RemoteLogin from './components/RemoteLogin.vue'
import {
  hasStoredToken,
  isLocalView,
  useAuthToken
} from './composables/useAuthToken'
import { useConfirmModal } from './composables/useConfirmModal'
import { Events, Window } from '@wailsio/runtime'
import { useI18n } from './i18n'
import {
  applyLoaderTheme,
  applyTheme,
  getStoredThemeId,
  initTheme,
  applyInterfaceVariant,
  loadPublicTheme,
  themeMap
} from './utils/theme.js'
import { useUpdater } from './composables/useUpdater'
import {
  ArrowDownToLine,
  ArrowLeft,
  ArrowRight,
  ArrowUpRight,
  Bell,
  Bot,
  CheckCircle2,
  Clock3,
  LogOut,
  Menu,
  Power,
  Radio,
  ScrollText,
  Search,
  Settings2,
  UserCheck,
  X,
  Zap
} from './icons'

const { token, initToken, setToken, clearToken, authHeaders, isWailsRuntime } =
  useAuthToken()

// Idioma del panel. El valor inicial sale del navegador/equipo (ver i18n);
// en cuanto llegan los ajustes del servidor manda settings.language.
const { t, locale, setLocale } = useI18n()

// Saber ya en el primer pintado si vamos a cargar la aplicación o a pedir el
// token: leer el almacenamiento del navegador es inmediato, así que no hay
// motivo para enseñar la animación de arranque y sustituirla un instante
// después por la pantalla del token.
const startsAuthenticated = hasStoredToken()
const needsRemoteLogin = ref(false)
const remoteLoginErrorKey = ref('')
const remoteLoginError = computed(() =>
  remoteLoginErrorKey.value ? t(remoteLoginErrorKey.value) : ''
)
const hasTelegramCredentials = ref(false)
const telegramSessionActive = ref(false)

// En un navegador local y sin sesión autorizada la API de configuración
// inicial responde sin token (el servidor solo lo permite desde 127.0.0.1 o
// localhost). En cuanto exista sesión, o si el acceso es remoto, se pide token.
const localSetupWithoutToken = () =>
  isLocalView() && !telegramSessionActive.value

const updateRemoteLoginRequirement = () => {
  // La ventana nativa obtiene el token por el binding de Wails y nunca debe
  // mostrar la pantalla de acceso por token, ni siquiera al completar el
  // asistente de Telegram.
  needsRemoteLogin.value = !isWailsRuntime() && !localSetupWithoutToken()
}

const downloads = ref([])
const listenerItems = ref([])
// Cifras de la sesión en curso: lo bajado desde que la aplicación está en
// marcha. Llegan en cada snapshot del servidor, que no cuenta el historial
// restaurado, así que tras un reinicio empiezan en cero de verdad.
const sessionStats = reactive({ completed: 0, failed: 0, skipped: 0 })
// Último ID del registro conocido por el servidor. Cambia en cada snapshot y
// es la señal que usa la vista de logs para pedir solo lo nuevo.
const logsSeq = ref(0)
const loading = ref(false)
const message = ref('')
const error = ref('')
const saving = ref(false)
const hydrated = ref(false)
// const host = window.location.host Footer
const logoUrl = `${import.meta.env.BASE_URL}telegramdl-android-icon.svg`
const activeView = ref('downloads')
const mobileMenuOpen = ref(false)
const sidebarCollapsed = ref(
  localStorage.getItem('tgdl_sidebar_collapsed') === 'true'
)
const toggleSidebarCollapsed = () => {
  sidebarCollapsed.value = !sidebarCollapsed.value
  localStorage.setItem('tgdl_sidebar_collapsed', String(sidebarCollapsed.value))
}
const disk = ref(null)

// ── Tema del panel (lógica en utils/theme.js: módulo sin estado reactivo) ──
// Aplica el tema guardado antes del primer pintado para evitar un parpadeo de color.
initTheme()

// Verifica si hay credenciales de Telegram configuradas (API ID y API Hash).
// Es un endpoint público que solo devuelve un booleano sin información sensible.
// Ahora también verifica si hay una sesión activa de Telegram.
const checkTelegramCredentials = async () => {
  try {
    const response = await fetch('/api/auth/has-credentials')
    if (!response.ok) return false
    const data = await response.json()
    if (data.language) setLocale(data.language)
    // Si la app ya tiene credenciales o está configurada, se requiere
    // autenticación por token en navegadores.
    hasTelegramCredentials.value =
      data.has_credentials === true || data.is_configured === true
    telegramSessionActive.value =
      data.has_active_session === true || data.is_configured === true
    return hasTelegramCredentials.value
  } catch {
    // Si falla, asumimos que no hay credenciales por seguridad
    hasTelegramCredentials.value = false
    telegramSessionActive.value = false
    return false
  }
}

const authStatus = ref({
  authenticated: localStorage.getItem('tgdl_auth') === 'true',
  state:
    localStorage.getItem('tgdl_auth') === 'true' ? 'LOGGED_IN' : 'UNCONFIGURED',
  has_credentials: true,
  user: JSON.parse(localStorage.getItem('tgdl_user') || 'null')
})

const settings = reactive({
  max_concurrent_downloads: 2,
  parallel_chunks: true,
  chunk_workers: 8,
  speed_limit: { value: 0, unit: 'MB' },
  min_free_space: { value: 0, unit: 'GB' },
  color_id: getStoredThemeId() ?? 5,
  interface_variant:
    localStorage.getItem('tgdl_interface_variant') === 'obsidian'
      ? 'obsidian'
      : 'classic',
  loader_color_id: 5,
  download_folder: '',
  organize_by_chat: true,
  minimize_to_tray: false,
  sound_notification: true,
  unlock_callbacks: true,
  thumbnails_enabled: false,
  bot_notifications: false,
  bot_file_naming_mode: 'auto',
  shutdown_when_done: false,
  close_when_done: false,
  language: '',
  proxy_enabled: false,
  proxy_type: 'socks5',
  proxy_host: '',
  proxy_port: 1080,
  proxy_username: '',
  proxy_password: '',
  proxy_secret: '',
  proxy_notice: ''
})

// El idioma elegido en Ajustes viaja en settings como cualquier otro ajuste:
// aquí se aplica a la interfaz (y a la caché del dispositivo) y el watch de
// siempre se encarga de guardarlo en el servidor un instante después.
watch(
  () => settings.language,
  (newVal) => {
    if (newVal) setLocale(newVal)
  }
)

const resetColor = () => {
  if (authStatus.value.user && authStatus.value.user.color_id !== undefined) {
    settings.color_id = authStatus.value.user.color_id
  } else {
    settings.color_id = 5
  }
}

const resetLoaderColor = () => {
  settings.loader_color_id = settings.color_id
}

watch(
  () => settings.interface_variant,
  (newVal) => {
    const variant = newVal === 'obsidian' ? 'obsidian' : 'classic'
    settings.interface_variant = variant
    localStorage.setItem('tgdl_interface_variant', variant)
    applyInterfaceVariant(variant)
  },
  { immediate: true }
)

watch(
  () => settings.color_id,
  (newVal) => {
    if (newVal !== undefined) applyTheme(newVal)
  }
)

watch(
  () => settings.loader_color_id,
  (newVal) => {
    if (newVal !== undefined) applyLoaderTheme(newVal)
  }
)

let timer
let socket
let reconnectTimer
let saveTimer
let updateCheckTimer
let disposed = false
let syncingSettings = false
let wailsEventsSubscribed = false
// Marca que este panel acaba de regenerar el token: el servidor cierra todos
// los WebSocket con 4401, incluido el de esta pestaña, y ese cierre no debe
// mandarla a la pantalla de token porque ya tiene el nuevo.
let tokenRotationInFlight = false
let tokenRotationTimer = null
const settingsSavePending = ref(false)
const websocketConnected = ref(false)
const bootstrapping = ref(true)
// La animación de arranque solo se muestra cuando de verdad se va a cargar la
// aplicación. Si ya sabemos que toca pedir el token, se espera en silencio a
// conocer el color y se pinta la pantalla del token directamente.
const showSplash = ref(startsAuthenticated)

// Sin token guardado se pide el color antes de pintar la pantalla del token,
// para que no aparezca primero en azul y cambie de color un instante después.
// Si el servidor tardara en responder, se muestra igualmente pasado un margen
// corto en lugar de dejar la pantalla en blanco.
if (!startsAuthenticated) {
  Promise.race([
    loadPublicTheme(),
    new Promise((resolve) => setTimeout(resolve, 400))
  ]).finally(async () => {
    bootstrapping.value = false
    // Verificar si hay credenciales de Telegram configuradas antes de decidir
    // qué pantalla mostrar. En local y sin sesión se muestra el AuthWizard
    // (configuración inicial sin token); en el resto, RemoteLogin.
    await checkTelegramCredentials()
    updateRemoteLoginRequirement()
    if (!needsRemoteLogin.value) {
      await fetchAuthStatus()
    }
  })
}
const resolvedFileNames = new Map()
const duplicatePrompted = new Set()

const isPlaceholderFileName = (name) =>
  /^mensaje_\d+$/i.test(String(name || '').trim())
const mergeDownloadNames = (items) =>
  items.map((item) => {
    const currentName = String(item.file_name || '').trim()
    if (currentName && !isPlaceholderFileName(currentName)) {
      resolvedFileNames.set(item.id, currentName)
    } else if (resolvedFileNames.has(item.id)) {
      return { ...item, file_name: resolvedFileNames.get(item.id) }
    }
    return item
  })

const formatSize = (bytes) => {
  if (!bytes) return '0 B'
  const k = 1024
  const sizes = ['B', 'KB', 'MB', 'GB', 'TB']
  const i = Math.floor(Math.log(bytes) / Math.log(k))
  return parseFloat((bytes / Math.pow(k, i)).toFixed(2)) + ' ' + sizes[i]
}

// Reserva mínima configurada en Ajustes, en texto legible, para el aviso de
// pausa por falta de espacio. El ajuste guarda valor y unidad por separado.
const formatMinFreeSpace = () => {
  const limit = settings.min_free_space || { value: 0, unit: 'GB' }
  const multipliers = {
    B: 1,
    KB: 1024,
    MB: 1024 ** 2,
    GB: 1024 ** 3,
    TB: 1024 ** 4
  }
  const bytes =
    Number(limit.value) *
    (multipliers[String(limit.unit || 'GB').toUpperCase()] || 1)
  return formatSize(bytes)
}

const parseSpeed = (speedStr) => {
  if (!speedStr || typeof speedStr !== 'string') return 0
  const match = speedStr.match(/^([\d.]+)\s*([A-Za-z]+)\/s$/)
  if (!match) return 0
  const multipliers = {
    B: 1,
    KB: 1024,
    MB: 1024 ** 2,
    GB: 1024 ** 3,
    TB: 1024 ** 4
  }
  return parseFloat(match[1]) * (multipliers[match[2].toUpperCase()] || 1)
}

const syncSettings = async (nextSettings) => {
  if (!nextSettings) return
  syncingSettings = true
  // color_id y loader_color_id viven como punteros en Go: mientras el usuario
  // no ha elegido tema llegan como null. Copiar ese null devolvería el panel
  // al azul por defecto en cada snapshot, así que se descarta y se conserva el
  // tema que ya está aplicado.
  const incoming = { ...nextSettings }
  if (incoming.color_id === null || incoming.color_id === undefined) {
    delete incoming.color_id
  }
  if (
    incoming.loader_color_id === null ||
    incoming.loader_color_id === undefined
  ) {
    delete incoming.loader_color_id
  }
  // Si el usuario acaba de tocar un interruptor local (notificaciones del
  // sidebar o botón de desbloqueo), no sobrescribirlo con el snapshot que
  // llegue por websocket: podría ser el anterior a que el autoguardado suba el
  // valor nuevo.
  if (userChangingSidebar) {
    for (const key of [
      'sound_notification',
      'bot_notifications',
      'close_when_done',
      'unlock_callbacks',
      'thumbnails_enabled'
    ]) {
      delete incoming[key]
    }
  }
  Object.assign(settings, incoming)
  if (!settings.speed_limit) {
    settings.speed_limit = { value: 0, unit: 'MB' }
  }
  if (!settings.min_free_space) {
    settings.min_free_space = { value: 0, unit: 'GB' }
  }
  await nextTick()
  syncingSettings = false
}

// Bandera para evitar que syncSettings sobrescriba cambios manuales del usuario
let userChangingSidebar = false
// El botón de miniaturas debe persistirse sin esperar el debounce para que las
// peticiones de imagen no lleguen antes de que el servidor lo tenga activado.
let immediateSettingsSave = false

const showMessage = (txt, isError = false) => {
  // Evalúa si el parámetro indica explícitamente un error
  const isErr = isError === true || isError === 'danger' || isError === 'error'

  if (isErr) {
    // La heurística mira el texto en español porque es el idioma en que el
    // backend redacta sus errores; el título del aviso sí va traducido.
    if (
      txt.toLowerCase().includes('espacio no es suficiente') ||
      txt.toLowerCase().includes('libera espacio')
    ) {
      openConfirm({
        title: t('settings.spaceTitle'),
        message: txt,
        confirmText: t('common.understood'),
        cancelText: '',
        type: 'danger',
        action: () => {}
      })
      return
    }
    error.value = txt
    setTimeout(() => {
      if (error.value === txt) error.value = ''
    }, 5000)
  } else {
    message.value = txt
    setTimeout(() => {
      if (message.value === txt) message.value = ''
    }, 3500)
  }
}

const { modal, openConfirm, handleConfirm, handleCancel } = useConfirmModal()

// Borra la sesión de panel guardada en el navegador. Sin esto, una pestaña con
// `tgdl_auth` antiguo pintaría el shell vacío («Servicio desconectado») aunque
// no haya token válido.
const clearStoredSession = () => {
  try {
    localStorage.removeItem('tgdl_auth')
    localStorage.removeItem('tgdl_user')
  } catch {
    // Sin almacenamiento disponible no hay sesión guardada que borrar.
  }
  authStatus.value = {
    ...authStatus.value,
    authenticated: false,
    state: 'UNCONFIGURED',
    user: null
  }
}

// Devuelve el panel a la pantalla de token cuando el token guardado deja de
// valer (401 HTTP o cierre 4401 del WebSocket por rotación) y detiene los
// bucles de arranque para no inundar el servidor con 401 cada segundo.
let returningToLogin = false
const returnToLogin = async () => {
  if (returningToLogin) return
  returningToLogin = true
  try {
    clearToken()
    clearStoredSession()
    disposed = true
    clearTimeout(timer)
    clearTimeout(reconnectTimer)
    clearInterval(updateCheckTimer)
    socket?.close()
    socket = undefined
    websocketConnected.value = false
    // Con credenciales se pide el token; si es local y no hay sesión
    // autorizada toca configurar Telegram sin token.
    await checkTelegramCredentials()
    updateRemoteLoginRequirement()
    if (!needsRemoteLogin.value) {
      await fetchAuthStatus()
    }
    bootstrapping.value = false
    await loadPublicTheme()
  } finally {
    returningToLogin = false
  }
}

const api = async (url, options = {}) => {
  const response = await fetch(url, {
    ...options,
    headers: { ...(options.headers || {}), ...authHeaders() }
  })
  if (response.status === 401) {
    if (isWailsRuntime()) {
      // En la ventana nativa el token puede haber rotado en el servidor: se
      // refresca por el binding para que la siguiente petición vuelva a entrar.
      await initToken()
    } else {
      await returnToLogin()
    }
    throw new Error(t('common.unauthorized'))
  }
  const data = await response.json().catch(() => ({}))
  if (!response.ok)
    throw new Error(data.detail || data.error || t('common.serverError'))
  return data
}

const fetchAuthStatus = async () => {
  try {
    const data = await api('/api/auth/status')
    authStatus.value = data
    if (data.language) setLocale(data.language)
    if (data.authenticated) {
      localStorage.setItem('tgdl_auth', 'true')
      localStorage.setItem('tgdl_user', JSON.stringify(data.user || null))
      if (data.user && data.user.color_id !== undefined)
        applyTheme(data.user.color_id)
    } else {
      localStorage.removeItem('tgdl_auth')
      localStorage.removeItem('tgdl_user')
      // El tema es una preferencia del dispositivo, no de la cuenta: no se
      // toca al perder la sesión (antes se forzaba aquí el azul por defecto y
      // la pantalla de acceso se repintaba siempre igual).
    }
  } catch (err) {
    console.error(t('console.sessionStatusError'), err)
  }
}

const logoutTelegram = async () => {
  openConfirm({
    title: t('settings.logoutTitle'),
    message: t('settings.logoutText'),
    confirmText: t('settings.logoutConfirm'),
    type: 'danger',
    action: async () => {
      try {
        // Content-Type JSON: si no hay token y no hay sesión, la puerta de
        // setup exige JSON en las mutaciones (respondaría 415).
        // SEC-27: revoke_token pide al servidor girar el token de acceso al
        // cerrar la sesión, para que nadie que aún lo conserve siga con
        // acceso al panel. Solo se manda AQUÍ: AuthWizard usa el mismo
        // endpoint para cancelar o retroceder el flujo de login y ahí el
        // token no debe girar (y sin token válido el servidor ignora el flag).
        await api('/api/auth/logout', {
          method: 'POST',
          headers: { 'Content-Type': 'application/json' },
          body: JSON.stringify({ revoke_token: true })
        })
        localStorage.removeItem('tgdl_auth')
        localStorage.removeItem('tgdl_user')
        if (isWailsRuntime()) {
          // SEC-27: el servidor acaba de girar el token y el binding devuelve
          // el nuevo; sin refrescarlo, la memoria quedaría con el viejo y la
          // siguiente petición daría 401.
          await initToken()
        } else {
          // SEC-27: en web el token girado ya no está guardado, así que la
          // sesión de panel queda cerrada. Réplica mínima del handler del 401
          // de api(): se limpia el token y se decide la pantalla con las
          // credenciales/sesión reales de Telegram (tras el logout ya no hay
          // sesión: en local se vuelve al AuthWizard sin token; en remoto se
          // pide el token).
          clearToken()
          await checkTelegramCredentials()
          updateRemoteLoginRequirement()
          loadPublicTheme()
        }
        await fetchAuthStatus()
        showMessage(t('settings.logoutOk'))
      } catch (err) {
        showMessage(err.message, true)
      }
    }
  })
}

const onAuthSuccess = async (newStatus) => {
  authStatus.value = newStatus
  if (
    newStatus &&
    (newStatus.authenticated || newStatus.state === 'LOGGED_IN')
  ) {
    localStorage.setItem('tgdl_auth', 'true')
    localStorage.setItem('tgdl_user', JSON.stringify(newStatus.user || null))
    if (newStatus.user && newStatus.user.color_id !== undefined)
      applyTheme(newStatus.user.color_id)
    // La sesión ya está autorizada: la puerta de configuración local sin token
    // se cierra, así que en un navegador local sin token toca pedir el acceso.
    telegramSessionActive.value = true
    updateRemoteLoginRequirement()
    if (!token.value) {
      await loadPublicTheme()
      return
    }
    await fetchAuthStatus()
    await fetchSettings()
    await fetchDownloads()
  }
}

const fetchDownloads = async () => {
  try {
    const data = await api('/api/downloads')
    if (Array.isArray(data)) {
      const normalizedDownloads = mergeDownloadNames(data)
      downloads.value = normalizedDownloads
      normalizedDownloads
        .filter((item) => item.status === 'duplicate')
        .forEach(promptDuplicateDownload)
      if (isWailsRuntime()) {
        websocketConnected.value = true
      }
    }
    error.value = ''
  } catch {
    websocketConnected.value = false
  }
}

// El WebSocket (o los eventos nativos de Wails) ya empujan el estado en
// tiempo real; este polling es solo el respaldo para cuando esa conexión
// está caída. Mientras esté sana, lo espaciamos mucho (chequeo de vida)
// en vez de repetir cada segundo la misma información que ya llegó por
// el canal push, que era el mayor costo de red/CPU en historiales grandes.
const scheduleDownloadsPoll = () => {
  if (disposed) return
  fetchDownloads().finally(() => {
    if (disposed) return
    const delay = websocketConnected.value ? 15000 : 1000
    timer = setTimeout(scheduleDownloadsPoll, delay)
  })
}

const fetchSettings = async () => {
  try {
    const data = await api('/api/settings')
    await syncSettings(data.settings)
    hydrated.value = true
    // Primera vez en este equipo (el servidor todavía no guarda idioma): se
    // queda el que detectó el sistema y esta asignación lo manda guardar a
    // través del autoguardado de ajustes.
    if (!settings.language) settings.language = locale.value
  } catch (err) {
    showMessage(err.message, true)
  }
}

const saveSettings = async (newSettings) => {
  if (newSettings && typeof newSettings === 'object') {
    Object.assign(settings, newSettings)
  }
  // Sin token no hay forma de guardar en el servidor. La pantalla de acceso
  // remota puede verse sin sesión: en ese caso la elección ya está aplicada y
  // guardada en el dispositivo, y el PUT solo provocaría un 401 que repintaría
  // el tema público encima del elegido.
  if (!token.value) {
    settingsSavePending.value = false
    return
  }
  clearTimeout(saveTimer)
  saving.value = true
  try {
    const data = await api('/api/settings', {
      method: 'PUT',
      headers: { 'Content-Type': 'application/json' },
      body: JSON.stringify(settings)
    })
    await syncSettings(data.settings)
    showMessage(t('settings.settingsSaved'))
  } catch (err) {
    showMessage(err.message, true)
  } finally {
    saving.value = false
    settingsSavePending.value = false
  }
}

let proxyNoticeModalOpen = false

const checkProxyNoticeModal = () => {
  if (settings.proxy_notice && !proxyNoticeModalOpen && !bootstrapping.value) {
    proxyNoticeModalOpen = true
    const noticeText = settings.proxy_notice
    openConfirm({
      title: t('settings.proxyNoticeTitle'),
      message: noticeText,
      confirmText: t('common.accept'),
      cancelText: null,
      type: 'primary',
      action: async () => {
        proxyNoticeModalOpen = false
        await dismissProxyNotice()
      },
      cancelAction: async () => {
        proxyNoticeModalOpen = false
        await dismissProxyNotice()
      }
    })
  }
}

const dismissProxyNotice = async () => {
  settings.proxy_notice = ''
  try {
    await fetch('/api/settings/dismiss-proxy-notice', {
      method: 'POST',
      headers: { ...authHeaders() }
    })
  } catch (err) {
    console.error('Could not dismiss proxy notice:', err)
  }
}

const regenerateToken = () => {
  openConfirm({
    title: t('settings.regenTitle'),
    message: t('settings.regenText'),
    confirmText: t('settings.regenConfirm'),
    type: 'danger',
    action: async () => {
      // El servidor rota el token y cierra con 4401 todos los WebSocket,
      // también el de esta pestaña: se marca la rotación antes de pedirla para
      // que ese cierre no se confunda con un token ajeno invalidado.
      tokenRotationInFlight = true
      clearTimeout(tokenRotationTimer)
      try {
        let newToken = ''
        if (isWailsRuntime() && window.go?.main?.App?.RegenerateLocalToken) {
          newToken = await window.go.main.App.RegenerateLocalToken()
        } else {
          const data = await api('/api/auth/token/regenerate', {
            method: 'POST'
          })
          newToken = data.token
        }
        setToken(newToken)
        // El WebSocket de esta pestaña se cerró con la rotación: se reconecta
        // aquí ya con el token nuevo.
        if (!isWailsRuntime()) connectWebSocket()
        showMessage(t('settings.regenOk'))
      } catch (err) {
        showMessage(err.message, true)
      } finally {
        // Margen para que llegue el cierre 4401 que provocó la rotación; a
        // partir de ahí, un 4401 sí significa volver a pedir el token.
        tokenRotationTimer = setTimeout(() => {
          tokenRotationInFlight = false
        }, 5000)
      }
    }
  })
}

const clearDownloadHistory = () => {
  openConfirm({
    title: t('settings.clearHistoryTitle'),
    message: t('settings.clearHistoryText'),
    confirmText: t('settings.clearHistoryConfirm'),
    type: 'danger',
    action: async () => {
      try {
        const data = await api('/api/downloads/history', { method: 'DELETE' })
        await fetchDownloads()
        showMessage(t('settings.historyCleared', { n: data.removed || 0 }))
      } catch (err) {
        showMessage(err.message, true)
      }
    }
  })
}

watch(
  settings,
  () => {
    if (!hydrated.value || syncingSettings) return
    settingsSavePending.value = true
    clearTimeout(saveTimer)
    const delay = immediateSettingsSave ? 0 : 450
    immediateSettingsSave = false
    saveTimer = setTimeout(saveSettings, delay)
  },
  { deep: true }
)

const startDownload = async (payload) => {
  const isObjectPayload = payload && typeof payload === 'object'
  const targetUrl =
    typeof payload === 'string'
      ? payload.trim()
      : isObjectPayload && typeof payload.url === 'string'
        ? payload.url.trim()
        : ''
  const unlockCallbacks =
    isObjectPayload && typeof payload.unlockCallbacks === 'boolean'
      ? payload.unlockCallbacks
      : settings.unlock_callbacks !== false
  if (!targetUrl) return
  loading.value = true
  try {
    await api('/api/download', {
      method: 'POST',
      headers: { 'Content-Type': 'application/json' },
      body: JSON.stringify({
        url: targetUrl,
        unlock_callbacks: unlockCallbacks
      })
    })
    showMessage(t('downloads.added'))
    await fetchDownloads()
  } catch (err) {
    showMessage(err.message, true)
  } finally {
    loading.value = false
  }
}

// Procesa la URL de inicio pasada desde línea de comandos
const processStartupURL = async (url) => {
  if (!url) return
  try {
    await startDownload(url)
  } catch (err) {
    console.error(t('console.startupUrlProcessError'), err)
    showMessage(err.message, true)
  }
}

const cancelDownload = async (id) => {
  try {
    await api('/api/cancel', {
      method: 'POST',
      headers: { 'Content-Type': 'application/json' },
      body: JSON.stringify({ id })
    })
    await fetchDownloads()
  } catch (err) {
    showMessage(err.message, true)
  }
}

const setDownloadPause = async (id, paused) => {
  try {
    await api(`/api/${paused ? 'pause' : 'resume'}`, {
      method: 'POST',
      headers: { 'Content-Type': 'application/json' },
      body: JSON.stringify({ id })
    })
    showMessage(paused ? t('downloads.pausedMsg') : t('downloads.resumedMsg'))
    await fetchDownloads()
  } catch (err) {
    showMessage(err.message, true)
  }
}

const retryDownload = async (item) => {
  try {
    await api('/api/retry', {
      method: 'POST',
      headers: { 'Content-Type': 'application/json' },
      body: JSON.stringify({ id: item.id })
    })
    showMessage(t('downloads.retrying'))
    await fetchDownloads()
  } catch (err) {
    showMessage(err.message, true)
  }
}

const pauseAllDownloads = async () => {
  try {
    await api('/api/downloads/pause-all', { method: 'POST' })
    showMessage(t('downloads.allPaused'))
    await fetchDownloads()
  } catch (err) {
    showMessage(err.message, true)
  }
}

const resumeAllDownloads = async () => {
  try {
    await api('/api/downloads/resume-all', { method: 'POST' })
    showMessage(t('downloads.allResumed'))
    await fetchDownloads()
  } catch (err) {
    showMessage(err.message, true)
  }
}

// Fija la prioridad de la cola según el orden de IDs recibido. Al terminar se
// vuelve a pedir la lista para mostrar el orden que quedó en el servidor.
const reorderDownloads = async (ids) => {
  try {
    await api('/api/downloads/reorder', {
      method: 'POST',
      headers: { 'Content-Type': 'application/json' },
      body: JSON.stringify({ ids })
    })
  } catch (err) {
    console.error(t('console.saveOrderError'), err)
    showMessage(err.message, true)
  }
  await fetchDownloads()
}

const cancelAllDownloads = async () => {
  openConfirm({
    title: t('downloads.cancelAllTitle'),
    message: t('downloads.cancelAllText'),
    confirmText: t('downloads.cancelAllConfirm'),
    type: 'danger',
    action: async () => {
      try {
        await api('/api/downloads/cancel-all', { method: 'POST' })
        showMessage(t('downloads.allCancelled'))
        await fetchDownloads()
      } catch (err) {
        showMessage(err.message, true)
      }
    }
  })
}

const deleteDownload = async (item) => {
  const removeEntry = async (deleteFile) => {
    try {
      await api(
        `/api/downloads/${encodeURIComponent(item.id)}?delete_file=${deleteFile}`,
        { method: 'DELETE' }
      )
      showMessage(
        deleteFile
          ? t('downloads.deletedMsg')
          : t('downloads.historyRemovedMsg')
      )
      await fetchDownloads()
    } catch (err) {
      showMessage(err.message, true)
    }
  }

  openConfirm({
    title: t('downloads.deleteTitle'),
    message: t('downloads.deleteChoiceText', { name: item.file_name }),
    confirmText: t('downloads.deleteConfirm'),
    cancelText: t('downloads.deleteHistoryOnly'),
    type: 'danger',
    action: () => removeEntry(true),
    cancelAction: () => removeEntry(false)
  })
}

const openFile = async (item) => {
  try {
    await api('/api/downloads/open', {
      method: 'POST',
      headers: { 'Content-Type': 'application/json' },
      body: JSON.stringify({ id: item.id })
    })
  } catch (err) {
    showMessage(err.message, true)
  }
}

const openFolder = async (item) => {
  try {
    await api('/api/downloads/open-folder', {
      method: 'POST',
      headers: { 'Content-Type': 'application/json' },
      body: JSON.stringify({ id: item.id })
    })
  } catch (err) {
    showMessage(err.message, true)
  }
}

const {
  version,
  updateInfo,
  releaseNotes,
  isUpdating,
  isUpdateForced,
  updateProgress,
  installUpdate,
  checkForUpdates
} = useUpdater({ api, showMessage, openConfirm })

const viewTitle = computed(
  () =>
    ({
      downloads: t('nav.downloads'),
      listener: t('nav.listener'),
      scanner: t('nav.scanner'),
      logs: t('nav.logs'),
      settings: t('nav.settings')
    })[activeView.value] || t('nav.downloads')
)

const speedText = computed(() =>
  settings.speed_limit.value > 0
    ? `${settings.speed_limit.value} ${settings.speed_limit.unit}/s`
    : t('sidebar.speedUnlimited')
)
const totalSpeed = computed(() => {
  const totalBytes = downloads.value.reduce(
    (acc, item) =>
      item.status === 'downloading' ? acc + parseSpeed(item.speed) : acc,
    0
  )
  return totalBytes > 0 ? formatSize(totalBytes) + '/s' : '0 B/s'
})

const wasSpaceCritical = ref(false)
const diskReserveNotified = ref(false)
const trackedQueueIds = new Set()
let queueNotificationArmed = false

const isDownloadFinished = (status) =>
  ['completed', 'skipped', 'failed', 'cancelled'].includes(status)
const isDownloadSuccessful = (status) =>
  ['completed', 'skipped'].includes(status)

const promptDuplicateDownload = (item) => {
  if (duplicatePrompted.has(item.id) || modal.show) return

  duplicatePrompted.add(item.id)
  openConfirm({
    title: t('downloads.duplicateTitle'),
    message: t('downloads.duplicateText', { name: item.file_name }),
    confirmText: t('downloads.duplicateConfirm'),
    cancelText: t('common.cancel'),
    type: 'primary',
    action: async () => {
      try {
        await api('/api/retry', {
          method: 'POST',
          headers: { 'Content-Type': 'application/json' },
          body: JSON.stringify({ id: item.id })
        })
        await fetchDownloads()
      } catch (err) {
        duplicatePrompted.delete(item.id)
        showMessage(err.message, true)
      }
    },
    cancelAction: async () => {
      // Cancelar el aviso de duplicado solo descarta la entrada del historial:
      // el archivo existente en disco (que pertenece a la descarga original)
      // no se toca.
      try {
        await api(
          `/api/downloads/${encodeURIComponent(item.id)}?delete_file=false`,
          { method: 'DELETE' }
        )
        await fetchDownloads()
      } catch (err) {
        showMessage(err.message, true)
      }
    }
  })
}

const maybeNotifyQueueFinished = (currentDownloads) => {
  if (!queueNotificationArmed || trackedQueueIds.size === 0) return

  const byID = new Map(currentDownloads.map((item) => [item.id, item]))
  for (const id of trackedQueueIds) {
    if (!byID.has(id)) trackedQueueIds.delete(id)
  }
  const trackedItems = [...trackedQueueIds]
    .map((id) => byID.get(id))
    .filter(Boolean)
  if (trackedItems.length === 0) {
    queueNotificationArmed = false
    return
  }
  if (!trackedItems.every((item) => isDownloadFinished(item.status))) return

  const successful = trackedItems.every((item) =>
    isDownloadSuccessful(item.status)
  )
  trackedQueueIds.clear()
  queueNotificationArmed = false

  if (successful && settings.sound_notification) {
    const isHiddenInTray =
      isWailsRuntime() &&
      (document.hidden || document.visibilityState === 'hidden')

    if (isHiddenInTray && window.go?.main?.App?.ShowQueueFinishedNotification) {
      window.go.main.App.ShowQueueFinishedNotification()
    } else {
      new Audio(`${import.meta.env.BASE_URL}notification.wav`)
        .play()
        .catch((e) => console.warn(t('console.audioBlocked'), e))
    }
  }
}

// ── Botones de notificación del sidebar ──
// Cada botón invierte su ajuste; la bandera userChangingSidebar evita que un
// snapshot del websocket devuelva el valor a lo que había justo antes del
// autoguardado (ver syncSettings).
const toggleSidebarSetting = (key) => {
  userChangingSidebar = true
  settings[key] = !settings[key]
  setTimeout(() => {
    userChangingSidebar = false
  }, 1000)
}

// El botón cuadrado de Descargas comparte la misma protección contra el
// snapshot del websocket mientras el autoguardado sube el valor.
const updateDownloadsSettings = (partial) => {
  if (!partial || typeof partial !== 'object') return
  userChangingSidebar = true
  if (Object.prototype.hasOwnProperty.call(partial, 'thumbnails_enabled')) {
    immediateSettingsSave = true
  }
  Object.assign(settings, partial)
  setTimeout(() => {
    userChangingSidebar = false
  }, 1000)
}

// Los botones llevan solo el icono, así que el tooltip del hover es el único
// sitio donde se leen el nombre del interruptor y su estado.
const sidebarToggleTip = (label, on) =>
  `${label} · ${on ? t('sidebar.stateOn') : t('sidebar.stateOff')}`

// ── Apagado del equipo al terminar la cola ──
// El ajuste viaja en settings.shutdown_when_done y lo guarda el watch de
// siempre. shutdownPendingAt es la marca unix del servidor en la que saltará
// el apagado programado (0 si no hay ninguno). La cuenta atrás usa el reloj
// del servidor: al server_time del último snapshot se le suma lo que ha pasado
// desde entonces según el reloj local, igualados en el instante de llegada.
// El pulso de 1 s es lo que hace avanzar el texto también en la app de
// escritorio, donde los snapshots solo llegan cuando algo cambia.
const shutdownPendingAt = ref(0)
const floodWaitUntil = ref(0)
const shutdownServerBase = ref(0)
const shutdownLocalBase = ref(0)
const nowTick = ref(0)
let countdownPulse

const serverTimeNow = () =>
  shutdownServerBase.value && shutdownLocalBase.value
    ? shutdownServerBase.value + (Date.now() / 1000 - shutdownLocalBase.value)
    : Date.now() / 1000

const shutdownCountdown = computed(() => {
  if (
    !shutdownPendingAt.value ||
    !shutdownServerBase.value ||
    nowTick.value < 0
  )
    return 0
  return Math.max(0, Math.ceil(shutdownPendingAt.value - serverTimeNow()))
})

const floodWaitCountdown = computed(() => {
  if (!floodWaitUntil.value || nowTick.value < 0) return 0
  return Math.max(0, Math.ceil(floodWaitUntil.value - serverTimeNow()))
})

if (typeof window !== 'undefined') {
  // Helper expuesto para probar el temporizador de FLOOD_WAIT desde la consola
  window.simulateFloodWait = (seconds = 45) => {
    const secs = Number(seconds) || 0
    if (secs <= 0) {
      window._simulatedFloodWaitUntil = 0
      floodWaitUntil.value = 0
    } else {
      const future = Date.now() / 1000 + secs
      window._simulatedFloodWaitUntil = future
      floodWaitUntil.value = future
    }
  }
}

const onShutdownButtonClick = () => {
  if (settings.shutdown_when_done) {
    settings.shutdown_when_done = false
    return
  }
  openConfirm({
    title: t('settings.shutdownTitle'),
    message: t('settings.shutdownText'),
    confirmText: t('settings.shutdownConfirm'),
    type: 'primary',
    action: async () => {
      settings.shutdown_when_done = true
    }
  })
}

const onShutdownToggle = (event) => {
  // El checkbox se revierte siempre: el estado es el que manda y solo cambia
  // al desarmar o al confirmar el modal; si no, quedaría marcado en la vista
  // aunque el usuario cancelara.
  const wantsActivate = event.target.checked
  event.target.checked = settings.shutdown_when_done
  if (!wantsActivate) {
    settings.shutdown_when_done = false
    return
  }
  openConfirm({
    title: t('settings.shutdownTitle'),
    message: t('settings.shutdownText'),
    confirmText: t('settings.shutdownConfirm'),
    type: 'primary',
    action: async () => {
      settings.shutdown_when_done = true
    }
  })
}

watch(
  () => disk.value,
  (newDisk) => {
    if (!newDisk) return
    if (newDisk.projected_free < 0) {
      if (!wasSpaceCritical.value && !modal.show) {
        wasSpaceCritical.value = true
        const needed = formatSize(Math.abs(newDisk.projected_free))
        openConfirm({
          title: t('settings.spaceCriticalTitle'),
          message: t('settings.spaceCriticalText', { needed }),
          confirmText: t('common.understood'),
          cancelText: '',
          type: 'danger',
          action: () => {}
        })
      }
    } else {
      wasSpaceCritical.value = false
    }
  },
  { deep: true }
)

const handleStateUpdate = (data) => {
  if (!data) return
  if (Array.isArray(data.downloads)) {
    const normalizedDownloads = mergeDownloadNames(data.downloads)
    downloads.value = normalizedDownloads
    normalizedDownloads
      .filter((item) => item.status === 'duplicate')
      .forEach(promptDuplicateDownload)
    data.downloads.forEach((item) => {
      if (['queued', 'downloading'].includes(item.status)) {
        trackedQueueIds.add(item.id)
        queueNotificationArmed = true
      }
    })
    maybeNotifyQueueFinished(data.downloads)
  }
  if (Array.isArray(data.listener)) {
    listenerItems.value = data.listener
  }
  if (typeof data.logs_seq === 'number') {
    logsSeq.value = data.logs_seq
  }
  if (data.disk) {
    disk.value = data.disk
  }
  if (typeof data.server_time === 'number') {
    shutdownServerBase.value = data.server_time
    shutdownLocalBase.value = Date.now() / 1000
  }
  if (typeof data.shutdown_pending_at === 'number') {
    shutdownPendingAt.value = data.shutdown_pending_at
  }
  if (typeof data.flood_wait_until === 'number') {
    const sim = window._simulatedFloodWaitUntil || 0
    const now = Date.now() / 1000
    if (sim > now && data.flood_wait_until === 0) {
      floodWaitUntil.value = sim
    } else {
      floodWaitUntil.value = data.flood_wait_until
    }
  }
  if (data.session_stats) {
    const { completed, failed, skipped } = data.session_stats
    sessionStats.completed = Number(completed) || 0
    sessionStats.failed = Number(failed) || 0
    sessionStats.skipped = Number(skipped) || 0
  }
  if (data.settings) {
    if (!settingsSavePending.value && !saving.value) {
      if (
        data.settings.proxy_notice ||
        (data.settings.proxy_enabled === false &&
          settings.proxy_enabled === true)
      ) {
        settings.proxy_enabled = false
        if (data.settings.proxy_notice) {
          settings.proxy_notice = data.settings.proxy_notice
        }
      }
      syncSettings(data.settings)
    }
    checkProxyNoticeModal()
  }
  // El backend marca esta bandera cuando una descarga se pausa porque el disco
  // libre llegó al mínimo reservado en Ajustes. Se avisa una sola vez por
  // episodio; la bandera se limpia cuando el disco vuelve a estar por encima.
  if (data.disk_reserve_low === true) {
    if (!diskReserveNotified.value && !modal.show) {
      diskReserveNotified.value = true
      openConfirm({
        title: t('downloads.diskReserveTitle'),
        message: t('downloads.diskReserveText', {
          reserve: formatMinFreeSpace()
        }),
        confirmText: t('common.understood'),
        cancelText: '',
        type: 'danger',
        action: () => {}
      })
    }
  } else if (data.disk_reserve_low === false) {
    diskReserveNotified.value = false
  }
}

const connectWebSocket = async () => {
  if (isWailsRuntime()) {
    websocketConnected.value = true
    if (!wailsEventsSubscribed) {
      wailsEventsSubscribed = true
      Events.On('tgdl:state', (ev) => {
        if (ev && ev.data) {
          handleStateUpdate(ev.data)
        }
      })
    }
    return
  }

  // Sin token no se abre el WebSocket: el handshake daría 401 y solo dejaría
  // el aviso de «Servicio desconectado» reintentando cada dos segundos. Sin
  // token la pantalla que manda es la de acceso.
  if (!token.value) {
    websocketConnected.value = false
    return
  }

  // El token viaja como subprotocolo, no en la URL. Las URL completas quedan
  // registradas en cualquier proxy o túnel por el que pase la conexión, que es
  // justo lo que se usa para el acceso remoto; la cabecera del subprotocolo no.
  const protocols = ['tgdl-v1', token.value]

  const wsUrl =
    window.location.host && !window.location.host.includes('wails')
      ? `${window.location.protocol === 'https:' ? 'wss:' : 'ws:'}//${window.location.host}/api/ws`
      : 'ws://127.0.0.1:8000/api/ws'

  try {
    // Referencia local: los handlers de una conexión ya reemplazada no deben
    // tocar el estado de la conexión nueva.
    const ws = new WebSocket(wsUrl, protocols)
    socket = ws
    ws.onopen = () => {
      if (socket === ws) websocketConnected.value = true
    }
    ws.onmessage = (event) => {
      try {
        const data = JSON.parse(event.data)
        if (data.type === 'state') {
          handleStateUpdate(data)
        }
      } catch (e) {
        console.error(e)
      }
    }
    ws.onclose = (event) => {
      if (socket !== ws) return
      websocketConnected.value = false
      // 4401: el servidor rotó el token y este panel quedó fuera. Si la
      // rotación la hizo esta misma pestaña, ya tiene el nuevo y reconecta
      // desde regenerateToken(); si no, hay que volver a pedirlo.
      if (event?.code === 4401) {
        if (!tokenRotationInFlight) returnToLogin()
        return
      }
      if (!disposed) reconnectTimer = setTimeout(connectWebSocket, 2000)
    }
    ws.onerror = () => {
      ws.close()
    }
  } catch {
    websocketConnected.value = false
    if (!disposed) reconnectTimer = setTimeout(connectWebSocket, 2000)
  }
}

const startApp = async () => {
  disposed = false

  // Iniciar servicios y comprobación inmediata
  connectWebSocket()
  scheduleDownloadsPoll()

  // Iniciamos el ciclo de actualizaciones de fondo inmediatamente para evitar esperas
  // La comprobación diferida no debe dispararse si el panel ya volvió a la
  // pantalla de acceso (sin token solo generaría un 401 en el registro).
  setTimeout(() => {
    if (isWailsRuntime() || token.value) checkForUpdates(false)
  }, 1000)
  // Cada 5 minutos: la API de GitHub solo admite 60 peticiones por hora y por
  // IP, y a 2 minutos se agotaba la cuota sin necesidad.
  updateCheckTimer = setInterval(() => checkForUpdates(false), 5 * 60 * 1000)

  const startBoot = Date.now()
  try {
    await Promise.all([
      fetchAuthStatus(),
      fetchSettings(),
      checkForUpdates(true)
    ])
    if (authStatus.value.authenticated) {
      await fetchDownloads().catch(() => {})
    }
  } catch (err) {
    console.error(t('console.startupError'), err)
  } finally {
    const elapsed = Date.now() - startBoot
    const minTime = 6500 // 4.5s animación + 2s de reposo con puntos
    const remaining = Math.max(0, minTime - elapsed)
    setTimeout(() => {
      bootstrapping.value = false
      checkProxyNoticeModal()
    }, remaining)
  }

  // Procesar URL de inicio si existe (solo en Wails runtime)
  if (isWailsRuntime() && window.go?.main?.App?.GetStartupURL) {
    try {
      const startupURL = await window.go.main.App.GetStartupURL()
      if (startupURL) {
        await processStartupURL(startupURL)
      }
    } catch (err) {
      console.error(t('console.startupUrlFetchError'), err)
    }
  }
}

// Valida un token recién introducido en la pantalla de login remoto antes de
// arrancar el resto de la app con él.
const handleRemoteLogin = async (value) => {
  remoteLoginErrorKey.value = ''
  setToken(value)
  try {
    await api('/api/system/info')
    needsRemoteLogin.value = false
    // Token aceptado: a partir de aquí sí se carga la aplicación, así que la
    // animación de arranque vuelve a tener sentido.
    showSplash.value = true
    bootstrapping.value = true
    await startApp()
  } catch {
    clearToken()
    remoteLoginErrorKey.value = 'remote.invalidToken'
  }
}

// Intercepción al minimizar al system tray
const handleMinimizeToTray = () => {
  if (!isWailsRuntime() || !settings.minimize_to_tray) return

  // Ocultar la ventana al tray (el backend Go maneja la ocultación y la notificación nativa)
  if (window.go?.main?.App?.HideToTray) {
    window.go.main.App.HideToTray()
  } else {
    Window.Hide()
  }
}

onMounted(async () => {
  if (isWailsRuntime()) {
    Events.On('wails:window:minimise', () => {
      handleMinimizeToTray()
    })
    document.addEventListener('visibilitychange', () => {
      if (document.visibilityState === 'hidden' && settings.minimize_to_tray) {
        handleMinimizeToTray()
      }
    })
  }

  // Pulso que hace avanzar la cuenta atrás del apagado programado aunque no
  // lleguen snapshots nuevos (en la ventana de escritorio son solo por evento).
  countdownPulse = setInterval(() => {
    nowTick.value++
  }, 1000)

  // Resolver el token de acceso antes de llamar a cualquier endpoint /api/*:
  // en la app de escritorio llega solo (binding nativo de Wails); en un
  // navegador remoto, si no hay uno guardado, pedimos la pantalla de login.
  await initToken()
  if (isWailsRuntime() || token.value) {
    await startApp()
  } else {
    bootstrapping.value = false
    // No hay token: cualquier sesión de panel que quedara guardada ya no vale,
    // así que se borra para no pintar el shell vacío con «Servicio
    // desconectado» en lugar de la pantalla de acceso.
    clearStoredSession()
    // Verificar si hay credenciales de Telegram configuradas antes de decidir
    // qué pantalla mostrar. En local sin sesión el AuthWizard puede configurar
    // Telegram sin token; en remoto o con sesión activa se pide el token.
    await checkTelegramCredentials()
    updateRemoteLoginRequirement()
    if (!needsRemoteLogin.value) {
      await fetchAuthStatus()
    }
    // Solo si creíamos tener token y resultó no haberlo: en el otro caso el
    // color ya se pidió antes de pintar nada.
    if (startsAuthenticated) {
      await loadPublicTheme()
    }
  }
})

onUnmounted(() => {
  disposed = true
  clearTimeout(timer)
  clearInterval(updateCheckTimer)
  clearTimeout(saveTimer)
  clearTimeout(reconnectTimer)
  clearTimeout(tokenRotationTimer)
  clearInterval(countdownPulse)
  socket?.close()
})
</script>

<template>
  <!-- Pantalla de arranque -->
  <transition name="fade">
    <div v-if="bootstrapping && showSplash" class="boot-screen">
      <div class="boot-container">
        <svg viewBox="0 0 500 150" class="hello-svg">
          <text
            x="50%"
            y="50%"
            text-anchor="middle"
            dominant-baseline="middle"
            class="hello-text"
          >
            <tspan class="c1">T</tspan>
            <tspan class="c2">e</tspan>
            <tspan class="c3">l</tspan>
            <tspan class="c4">e</tspan>
            <tspan class="c5">g</tspan>
            <tspan class="c6">r</tspan>
            <tspan class="c7">a</tspan>
            <tspan class="c8">m</tspan>
            <tspan class="c9">D</tspan>
            <tspan class="c10">L</tspan>
            <tspan class="dots" dx="20" dy="8">
              <tspan class="dot1">●</tspan>
              <tspan class="dot2">●</tspan>
              <tspan class="dot3">●</tspan>
            </tspan>
          </text>
        </svg>
      </div>
    </div>
  </transition>

  <template v-if="!bootstrapping">
    <!-- Diálogo de actualización obligatoria -->
    <div v-if="updateInfo && isUpdateForced" class="update-required-overlay">
      <div class="update-card">
        <Zap :size="48" class="update-icon" />
        <h2>{{ t('update.forcedTitle') }}</h2>
        <p v-if="!isUpdating">
          {{ t('update.forcedText', { version: updateInfo.latest }) }}
        </p>

        <section
          v-if="releaseNotes?.text && !isUpdating"
          class="update-release-notes"
        >
          <h3>{{ t('update.releaseNotesHeading') }}</h3>
          <p>{{ releaseNotes.text }}</p>
        </section>

        <div class="update-action-area" :class="{ 'is-loading': isUpdating }">
          <button
            v-if="!isUpdating"
            class="primary-button update-btn"
            @click="installUpdate"
          >
            <span>{{ t('update.updateNow') }}</span>
            <ArrowUpRight :size="18" />
          </button>

          <div v-else class="update-progress-container">
            <div class="update-status-text">
              {{
                updateProgress.status === 'downloading'
                  ? t('update.statusDownloading')
                  : updateProgress.status === 'extracting'
                    ? t('update.statusExtracting')
                    : updateProgress.status === 'finishing'
                      ? t('update.statusFinishing')
                      : t('update.statusStarting')
              }}
            </div>
            <div class="update-progress-bar">
              <div
                class="update-progress-fill"
                :style="{ width: updateProgress.percentage + '%' }"
              >
                <div class="nitro-wind">
                  <span></span><span></span><span></span><span></span>
                </div>
              </div>
            </div>
            <div class="update-progress-stats">
              <span
                >{{ formatSize(updateProgress.downloaded) }} /
                {{ formatSize(updateProgress.total) }}</span
              >
              <span>{{ updateProgress.percentage }}%</span>
            </div>
          </div>
        </div>

        <div v-if="isUpdating" class="update-warning">
          {{ t('update.doNotClose') }}
        </div>

        <small>{{
          t('update.currentVersion', { version: updateInfo.current })
        }}</small>
      </div>
    </div>

    <!-- Login remoto: token de acceso a la API (solo en navegador/remoto sin token guardado) -->
    <RemoteLogin
      v-if="needsRemoteLogin"
      :error="remoteLoginError"
      @submit="handleRemoteLogin"
    />

    <!-- Asistente de Autenticación -->
    <AuthWizard
      v-else-if="!authStatus.authenticated || !token"
      :auth-status="authStatus"
      :settings="settings"
      @auth-success="onAuthSuccess"
      @update:settings="(partial) => Object.assign(settings, partial)"
      @save-settings="saveSettings"
      @dismiss-proxy-notice="dismissProxyNotice"
    />

    <ObsidianRoseShell
      v-else-if="settings.interface_variant === 'obsidian'"
      :active-view="activeView"
      :view-title="viewTitle"
      :version="version"
      :logo-url="logoUrl"
      :total-speed="totalSpeed"
      :flood-wait-countdown="floodWaitCountdown"
      :websocket-connected="websocketConnected"
      :settings="settings"
      :downloads="downloads"
      :disk="disk"
      :user="authStatus.user"
      :speed-text="speedText"
      :shutdown-countdown="shutdownCountdown"
      :message="message"
      :error="error"
      @navigate="(view) => (activeView = view)"
      @toggle-setting="toggleSidebarSetting"
      @shutdown-toggle="onShutdownToggle"
      @logout="logoutTelegram"
    >
      <div class="view-container">
        <DownloadsView
          v-show="activeView === 'downloads'"
          :downloads="downloads"
          :disk="disk"
          :settings="settings"
          :loading="loading"
          :flood-wait-countdown="floodWaitCountdown"
          :session-completed="sessionStats.completed"
          :session-skipped="sessionStats.skipped"
          @start-download="startDownload"
          @update:settings="updateDownloadsSettings"
          @pause-download="(id) => setDownloadPause(id, true)"
          @resume-download="(id) => setDownloadPause(id, false)"
          @cancel-download="cancelDownload"
          @retry-download="retryDownload"
          @delete-download="deleteDownload"
          @open-file="openFile"
          @open-folder="openFolder"
          @pause-all="pauseAllDownloads"
          @resume-all="resumeAllDownloads"
          @cancel-all="cancelAllDownloads"
          @reorder-downloads="reorderDownloads"
        />

        <ListenerView
          v-show="activeView === 'listener'"
          :active="activeView === 'listener'"
          :notify="showMessage"
          :disk="disk"
          :initialItems="listenerItems"
          :settings="settings"
        />

        <KeepAlive>
          <ScannerView
            v-show="activeView === 'scanner'"
            :active="activeView === 'scanner'"
            :notify="showMessage"
            :disk="disk"
            :settings="settings"
          />
        </KeepAlive>

        <LogsView
          v-show="activeView === 'logs'"
          :notify="showMessage"
          :logsSeq="logsSeq"
          :active="activeView === 'logs'"
        />

        <SettingsView
          v-show="activeView === 'settings'"
          :release-notes="releaseNotes"
          :version="version"
          :settings="settings"
          :saving="saving"
          :themeMap="themeMap"
          :api-token="token"
          :notify="showMessage"
          @update:settings="(partial) => Object.assign(settings, partial)"
          @save-settings="saveSettings"
          @clear-history="clearDownloadHistory"
          @reset-color="resetColor"
          @reset-loader-color="resetLoaderColor"
          @regenerate-token="regenerateToken"
        />
      </div>

      <ConfirmModal
        :show="modal.show"
        :title="modal.title"
        :message="modal.message"
        :confirmText="modal.confirmText"
        :cancelText="modal.cancelText"
        :type="modal.type"
        @confirm="handleConfirm"
        @cancel="handleCancel"
      />
    </ObsidianRoseShell>

    <!-- El shell clásico se conserva para los temas anteriores. -->
    <div
      v-else
      class="app-shell"
      :class="{ 'sidebar-collapsed': sidebarCollapsed }"
    >
      <aside
        class="sidebar"
        :class="{ 'mobile-open': mobileMenuOpen, collapsed: sidebarCollapsed }"
      >
        <div class="sidebar-main">
          <div class="brand">
            <span class="brand-mark"><img :src="logoUrl" alt="" /></span>
            <div class="brand-text">
              <svg viewBox="0 0 130 45" class="brand-svg">
                <!-- Nombre de la App animado letra a letra -->
                <text x="0" y="18" class="brand-logo-text">
                  <tspan class="b1">T</tspan>
                  <tspan class="b2">e</tspan>
                  <tspan class="b3">l</tspan>
                  <tspan class="b4">e</tspan>
                  <tspan class="b5">g</tspan>
                  <tspan class="b6">r</tspan>
                  <tspan class="b7">a</tspan>
                  <tspan class="b8">m</tspan>
                  <tspan class="brand-accent b9">D</tspan>
                  <tspan class="brand-accent b10">L</tspan>
                </text>
                <!-- Versión animada sincronizada con el texto de arriba -->
                <text x="0" y="38" class="brand-version-text" v-if="version">
                  <tspan
                    v-for="(char, i) in ('v' + version).split('')"
                    :key="i"
                    :class="'b' + (i + 1)"
                  >
                    {{ char }}
                  </tspan>
                </text>
              </svg>
            </div>
            <button
              class="mobile-menu-toggle"
              type="button"
              :aria-expanded="mobileMenuOpen"
              :aria-label="t('nav.openMenu')"
              @click="mobileMenuOpen = !mobileMenuOpen"
            >
              <X v-if="mobileMenuOpen" :size="20" />
              <Menu v-else :size="20" />
            </button>
          </div>
          <nav class="sidebar-nav">
            <button
              :title="t('nav.downloads')"
              :aria-label="t('nav.downloads')"
              :class="{ selected: activeView === 'downloads' }"
              @click="
                () => {
                  activeView = 'downloads'
                  mobileMenuOpen = false
                }
              "
            >
              <ArrowDownToLine :size="16" /> {{ t('nav.downloads') }}
            </button>
            <button
              :title="t('nav.listener')"
              :aria-label="t('nav.listener')"
              :class="{ selected: activeView === 'listener' }"
              @click="
                () => {
                  activeView = 'listener'
                  mobileMenuOpen = false
                }
              "
            >
              <Radio :size="16" /> {{ t('nav.listener') }}
            </button>
            <button
              :title="t('nav.scanner')"
              :aria-label="t('nav.scanner')"
              :class="{ selected: activeView === 'scanner' }"
              @click="
                () => {
                  activeView = 'scanner'
                  mobileMenuOpen = false
                }
              "
            >
              <Search :size="16" /> {{ t('nav.scanner') }}
            </button>
            <button
              :title="t('nav.logs')"
              :aria-label="t('nav.logs')"
              :class="{ selected: activeView === 'logs' }"
              @click="
                () => {
                  activeView = 'logs'
                  mobileMenuOpen = false
                }
              "
            >
              <ScrollText :size="16" /> {{ t('nav.logs') }}
            </button>
            <button
              :title="t('nav.settings')"
              :aria-label="t('nav.settings')"
              :class="{ selected: activeView === 'settings' }"
              @click="
                () => {
                  activeView = 'settings'
                  mobileMenuOpen = false
                }
              "
            >
              <Settings2 :size="16" /> {{ t('nav.settings') }}
            </button>
          </nav>
        </div>

        <div class="sidebar-footer">
          <!-- Notificaciones y acciones rápidas: tres botones de solo icono en una misma línea.
               El hover explica qué es cada uno y en qué estado está, y el color de acento marca el encendido. -->
          <div class="sidebar-notifications">
            <button
              type="button"
              class="sidebar-toggle"
              :class="{ armed: settings.sound_notification }"
              :title="
                sidebarToggleTip(
                  t('sidebar.soundLabel'),
                  settings.sound_notification
                )
              "
              :aria-label="t('sidebar.soundLabel')"
              :aria-pressed="settings.sound_notification"
              @click="toggleSidebarSetting('sound_notification')"
            >
              <Bell :size="16" />
            </button>
            <button
              type="button"
              class="sidebar-toggle"
              :class="{ armed: settings.bot_notifications }"
              :title="
                sidebarToggleTip(
                  t('sidebar.botLabel'),
                  settings.bot_notifications
                )
              "
              :aria-label="t('sidebar.botLabel')"
              :aria-pressed="settings.bot_notifications"
              @click="toggleSidebarSetting('bot_notifications')"
            >
              <Bot :size="16" />
            </button>
            <button
              v-if="sidebarCollapsed"
              type="button"
              class="sidebar-toggle sidebar-shutdown-icon"
              :class="{
                armed: settings.shutdown_when_done,
                pending: shutdownCountdown > 0
              }"
              :title="
                settings.shutdown_when_done
                  ? t('sidebar.shutdownTipArmed')
                  : t('sidebar.shutdownTipIdle')
              "
              :aria-label="t('sidebar.shutdownLabel')"
              :aria-pressed="settings.shutdown_when_done"
              @click="onShutdownButtonClick"
            >
              <Power :size="16" />
            </button>
            <button
              type="button"
              class="sidebar-toggle"
              :class="{ armed: settings.close_when_done }"
              :title="
                sidebarToggleTip(
                  t('sidebar.closeLabel'),
                  settings.close_when_done
                )
              "
              :aria-label="t('sidebar.closeLabel')"
              :aria-pressed="settings.close_when_done"
              @click="toggleSidebarSetting('close_when_done')"
            >
              <LogOut :size="16" />
            </button>
          </div>

          <div
            v-if="!sidebarCollapsed"
            class="sidebar-shutdown"
            :class="{
              armed: settings.shutdown_when_done,
              pending: shutdownCountdown > 0
            }"
          >
            <div class="shutdown-row">
              <div class="shutdown-info">
                <Power :size="15" />
                <div class="shutdown-text">
                  <span class="shutdown-label">{{
                    t('sidebar.shutdownLabel')
                  }}</span>
                </div>
              </div>
              <label
                class="switch"
                :title="
                  settings.shutdown_when_done
                    ? t('sidebar.shutdownTipArmed')
                    : t('sidebar.shutdownTipIdle')
                "
              >
                <input
                  type="checkbox"
                  :checked="settings.shutdown_when_done"
                  @change="onShutdownToggle"
                />
                <span></span>
              </label>
            </div>
            <small v-if="shutdownCountdown > 0" class="shutdown-sub">
              {{ t('sidebar.shutdownCountdown', { n: shutdownCountdown }) }}
            </small>
            <small v-else-if="settings.shutdown_when_done" class="shutdown-sub">
              {{ t('sidebar.shutdownArmed') }}
            </small>
          </div>

          <div v-if="authStatus.user" class="sidebar-user-badge">
            <div class="user-info">
              <UserCheck :size="14" class="user-icon" />
              <span class="user-name">{{ authStatus.user.first_name }}</span>
            </div>
            <button
              class="logout-btn"
              :title="t('sidebar.logoutTip')"
              @click="logoutTelegram"
            >
              <LogOut :size="13" />
            </button>
          </div>

          <div
            class="sidebar-status"
            :class="{ 'is-disconnected': !websocketConnected }"
          >
            <span
              class="status-dot"
              :class="{ disconnected: !websocketConnected }"
            ></span>
            <span>{{
              websocketConnected
                ? t('sidebar.serviceConnected')
                : t('sidebar.serviceDisconnected')
            }}</span>
          </div>

          <div class="sidebar-bottom">
            <span class="mini-label">{{ t('sidebar.currentLimit') }}</span>
            <strong>{{
              t('sidebar.downloadsCount', {
                n: settings.max_concurrent_downloads
              })
            }}</strong>
            <span>{{ speedText }}</span>
          </div>
        </div>
      </aside>

      <button
        type="button"
        class="sidebar-collapse-toggle"
        :title="
          sidebarCollapsed ? t('nav.expandSidebar') : t('nav.collapseSidebar')
        "
        :aria-label="
          sidebarCollapsed ? t('nav.expandSidebar') : t('nav.collapseSidebar')
        "
        :aria-expanded="!sidebarCollapsed"
        @click="toggleSidebarCollapsed"
      >
        <ArrowRight v-if="sidebarCollapsed" :size="17" />
        <ArrowLeft v-else :size="17" />
      </button>

      <main class="main-content">
        <header class="topbar">
          <div>
            <span class="eyebrow">{{ t('sidebar.controlPanel') }}</span>
            <h1>{{ viewTitle }}</h1>
          </div>
          <div class="topbar-meta">
            <span
              v-if="floodWaitCountdown > 0"
              class="topbar-flood-pill"
              :title="t('downloads.floodBannerTitle')"
            >
              <Clock3 :size="13" /> FLOOD_WAIT ({{ floodWaitCountdown }}s)
            </span>
            <span>{{ t('sidebar.totalSpeed', { speed: totalSpeed }) }}</span>
          </div>
        </header>

        <div v-if="message" class="toast success">
          <CheckCircle2 :size="15" /> {{ message }}
        </div>
        <div v-if="error" class="toast danger">{{ error }}</div>

        <!-- Contenedor Modular de Vistas -->
        <div class="view-container">
          <DownloadsClassicView
            v-show="activeView === 'downloads'"
            :downloads="downloads"
            :disk="disk"
            :settings="settings"
            :loading="loading"
            :flood-wait-countdown="floodWaitCountdown"
            :session-completed="sessionStats.completed"
            :session-skipped="sessionStats.skipped"
            @start-download="startDownload"
            @update:settings="updateDownloadsSettings"
            @pause-download="(id) => setDownloadPause(id, true)"
            @resume-download="(id) => setDownloadPause(id, false)"
            @cancel-download="cancelDownload"
            @retry-download="retryDownload"
            @delete-download="deleteDownload"
            @open-file="openFile"
            @open-folder="openFolder"
            @pause-all="pauseAllDownloads"
            @resume-all="resumeAllDownloads"
            @cancel-all="cancelAllDownloads"
            @reorder-downloads="reorderDownloads"
          />

          <ListenerView
            v-show="activeView === 'listener'"
            :active="activeView === 'listener'"
            :notify="showMessage"
            :disk="disk"
            :initialItems="listenerItems"
            :settings="settings"
          />

          <KeepAlive>
            <ScannerView
              v-show="activeView === 'scanner'"
              :active="activeView === 'scanner'"
              :notify="showMessage"
              :disk="disk"
              :settings="settings"
            />
          </KeepAlive>

          <LogsView
            v-show="activeView === 'logs'"
            :notify="showMessage"
            :logsSeq="logsSeq"
            :active="activeView === 'logs'"
          />

          <SettingsView
            v-show="activeView === 'settings'"
            :release-notes="releaseNotes"
            :version="version"
            :settings="settings"
            :saving="saving"
            :themeMap="themeMap"
            :api-token="token"
            :notify="showMessage"
            @update:settings="(partial) => Object.assign(settings, partial)"
            @save-settings="saveSettings"
            @clear-history="clearDownloadHistory"
            @reset-color="resetColor"
            @reset-loader-color="resetLoaderColor"
            @regenerate-token="regenerateToken"
          />
        </div>

        <ConfirmModal
          :show="modal.show"
          :title="modal.title"
          :message="modal.message"
          :confirmText="modal.confirmText"
          :cancelText="modal.cancelText"
          :type="modal.type"
          @confirm="handleConfirm"
          @cancel="handleCancel"
        />

        <!-- Footer del sitio 
        <footer>
          {{ t('sidebar.footer', { host }) }}
        </footer>
        -->
      </main>
    </div>
  </template>
</template>

<style>
@font-face {
  font-family: 'LoaderFont';
  src:
    url('/fonts/loader.ttf') format('truetype'),
    url('/fonts/loader.otf') format('opentype');
  font-weight: normal;
  font-style: normal;
}

.boot-screen {
  position: fixed;
  inset: 0;
  background: var(--user-bg-base);
  background-image: radial-gradient(
    circle at 70% -10%,
    var(--user-bg-top) 0,
    var(--user-bg-base) 40%
  );
  display: flex;
  align-items: center;
  justify-content: center;
  z-index: 10000;
}
.boot-container {
  width: 100%;
  display: flex;
  justify-content: center;
  align-items: center;
}
.hello-svg {
  width: 90%;
  max-width: 600px;
  overflow: visible;
}
.hello-text {
  font-family: 'LoaderFont', cursive;
  font-weight: 700;
  font-size: 86px;
  filter: drop-shadow(0 0 25px var(--loader-glow));
}

.hello-text tspan:not(.dots):not(.dot1):not(.dot2):not(.dot3) {
  fill: var(--loader-primary);
  fill-opacity: 0;
  stroke: var(--loader-primary);
  stroke-width: 1.2;
  stroke-dasharray: 400;
  stroke-dashoffset: 400;
  animation: writeAndFill 1.8s cubic-bezier(0.445, 0.05, 0.55, 0.95) forwards;
}

/* Retrasos escalonados equilibrados para Dancing Script */
.c1 {
  animation-delay: 0.1s;
}
.c2 {
  animation-delay: 0.5s;
}
.c3 {
  animation-delay: 0.9s;
}
.c4 {
  animation-delay: 1.3s;
}
.c5 {
  animation-delay: 1.7s;
}
.c6 {
  animation-delay: 2.1s;
}
.c7 {
  animation-delay: 2.5s;
}
.c8 {
  animation-delay: 2.9s;
}
.c9 {
  animation-delay: 3.3s;
}
.c10 {
  animation-delay: 3.7s;
}

.dots {
  font-family: Arial, sans-serif;
  font-weight: bold;
  font-size: 24px;
  stroke: none !important;
  stroke-width: 0 !important;
  vertical-align: middle;
}

.dot1,
.dot2,
.dot3 {
  opacity: 0;
  fill: var(--loader-primary) !important;
  animation: dotFade 1.5s infinite;
}

.dot1 {
  animation-delay: 4.2s;
}
.dot2 {
  animation-delay: 4.4s;
}
.dot3 {
  animation-delay: 4.6s;
}

@keyframes dotFade {
  0%,
  100% {
    opacity: 0;
  }
  50% {
    opacity: 1;
  }
}

@keyframes writeAndFill {
  0% {
    stroke-dashoffset: 400;
    fill-opacity: 0;
  }
  40% {
    fill-opacity: 0.3;
  }
  100% {
    stroke-dashoffset: 0;
    fill-opacity: 1;
  }
}

@keyframes write {
  to {
    stroke-dashoffset: 0;
  }
}

@keyframes fillText {
  from {
    fill: transparent;
  }
  to {
    fill: var(--user-primary);
  }
}

.fade-enter-active,
.fade-leave-active {
  transition: opacity 0.8s ease;
}
.fade-enter-from,
.fade-leave-to {
  opacity: 0;
}

/* Animación del Logo en el Sidebar */
.brand-svg {
  width: 120px;
  height: 40px;
  overflow: visible;
  display: block;
}
.brand-logo-text {
  font-family: 'Space Grotesk', sans-serif;
  font-weight: 700;
  font-size: 19px;
  fill: #f3f8ff;
}
.brand-version-text {
  font-family: 'DM Sans', sans-serif;
  font-size: 11px;
  fill: var(--user-text-dim);
  font-weight: 500;
  letter-spacing: 0.05em;
}
.brand-logo-text .brand-accent {
  fill: var(--user-accent);
}
.brand-logo-text tspan,
.brand-version-text tspan {
  opacity: 0;
  fill-opacity: 0;
  stroke: #f3f8ff;
  stroke-width: 0.4;
  stroke-dasharray: 80;
  stroke-dashoffset: 80;
  display: inline-block;
  animation: brandSweepWritingLoop 8s ease-in-out infinite;
}
.brand-version-text tspan {
  stroke: var(--user-text-dim);
  fill: var(--user-text-dim);
}
.brand-logo-text .brand-accent {
  stroke: var(--user-accent);
}

/* Stagger compartido: la letra N del nombre y la letra N de la versión aparecen juntas */
.b1 {
  animation-delay: 1s;
}
.b2 {
  animation-delay: 1.12s;
}
.b3 {
  animation-delay: 1.24s;
}
.b4 {
  animation-delay: 1.36s;
}
.b5 {
  animation-delay: 1.48s;
}
.b6 {
  animation-delay: 1.6s;
}
.b7 {
  animation-delay: 1.72s;
}
.b8 {
  animation-delay: 1.84s;
}
.b9 {
  animation-delay: 1.96s;
}
.b10 {
  animation-delay: 2.08s;
}

@keyframes brandSweepWritingLoop {
  0% {
    opacity: 0;
    fill-opacity: 0;
    stroke-dashoffset: 80;
    transform: translateX(-15px);
  }
  25% {
    /* Entrada: se escribe y se llena mientras se desliza */
    opacity: 1;
    fill-opacity: 1;
    stroke-dashoffset: 0;
    transform: translateX(0);
  }
  75% {
    /* Pausa: texto fijo y sólido */
    opacity: 1;
    fill-opacity: 1;
    stroke-dashoffset: 0;
    transform: translateX(0);
  }
  90% {
    /* Salida: se desliza a la derecha y se desvanece */
    opacity: 0;
    fill-opacity: 0;
    transform: translateX(15px);
  }
  100% {
    opacity: 0;
  }
}

.update-required-overlay {
  position: fixed;
  top: 0;
  left: 0;
  right: 0;
  bottom: 0;
  background: color-mix(in srgb, var(--user-bg-base), transparent 5%);
  backdrop-filter: blur(8px);
  z-index: 9999;
  display: flex;
  align-items: center;
  justify-content: center;
  padding: 20px;
}
.update-release-notes {
  width: 100%;
  max-height: 30vh;
  overflow-y: auto;
  margin: 12px 0 18px;
  padding: 14px 16px;
  box-sizing: border-box;
  text-align: left;
  border: 1px solid var(--user-border);
  border-radius: 12px;
  background: var(--user-bg-base);
}

.update-release-notes h3 {
  margin: 0 0 8px;
  color: var(--user-text);
  font-size: 0.88rem;
}

.update-release-notes p {
  margin: 0;
  color: var(--user-text-dim);
  font-size: 0.82rem;
  line-height: 1.6;
  white-space: pre-wrap;
  overflow-wrap: anywhere;
}

.update-card {
  background: var(--user-surface);
  border: 1px solid var(--user-border);
  border-radius: 24px;
  padding: 40px;
  width: min(560px, 100%);
  max-width: 560px;
  box-sizing: border-box;
  text-align: center;
  box-shadow: 0 25px 50px -12px rgba(0, 0, 0, 0.5);
}
.update-icon {
  color: var(--user-primary);
  margin-bottom: 20px;
}
.update-card h2 {
  color: #f8fafc;
  margin-bottom: 12px;
  font-size: 24px;
}
.update-card p {
  color: var(--user-text-dim);
  margin-bottom: 30px;
  line-height: 1.6;
}
.update-action-area {
  transition: all 0.6s cubic-bezier(0.34, 1.56, 0.64, 1);
  min-height: 80px;
  display: flex;
  flex-direction: column;
  justify-content: center;
  position: relative;
}
.update-action-area.is-loading {
  transform: translateY(-5px);
}
.update-progress-container {
  width: 100%;
  text-align: left;
  animation: morphReveal 0.8s cubic-bezier(0.19, 1, 0.22, 1);
}
.update-status-text {
  color: #f8fafc;
  font-size: 14px;
  margin-bottom: 12px;
  font-weight: 600;
  text-transform: uppercase;
  letter-spacing: 0.05em;
}
.update-progress-bar {
  height: 16px;
  background: var(--user-bg-base);
  border-radius: 20px;
  overflow: hidden;
  margin-bottom: 10px;
  position: relative;
  border: 1px solid var(--user-border);
  box-shadow: inset 0 2px 8px rgba(0, 0, 0, 0.5);
}
.update-progress-fill {
  height: 100%;
  background: linear-gradient(
    90deg,
    var(--user-bg-top),
    var(--user-primary),
    var(--user-accent)
  );
  transition: width 0.4s cubic-bezier(0.1, 0.7, 0.1, 1);
  position: relative;
  display: flex;
  align-items: center;
  justify-content: flex-end;
}

/* Efecto Nitro-Wind */
.nitro-wind {
  position: absolute;
  top: 0;
  left: 0;
  right: 0;
  bottom: 0;
  overflow: hidden;
  pointer-events: none;
}
.nitro-wind span {
  position: absolute;
  background: linear-gradient(
    90deg,
    transparent,
    rgba(255, 255, 255, 0.6),
    transparent
  );
  height: 2px;
  border-radius: 2px;
  animation: windBackwards 0.6s linear infinite;
}
.nitro-wind span:nth-child(1) {
  top: 25%;
  width: 40px;
  animation-duration: 0.4s;
}
.nitro-wind span:nth-child(2) {
  top: 50%;
  width: 60px;
  animation-duration: 0.7s;
  animation-delay: 0.1s;
}
.nitro-wind span:nth-child(3) {
  top: 75%;
  width: 30px;
  animation-duration: 0.5s;
  animation-delay: 0.2s;
}
.nitro-wind span:nth-child(4) {
  top: 40%;
  width: 50px;
  animation-duration: 0.8s;
  animation-delay: 0.3s;
}

.update-progress-stats {
  display: flex;
  justify-content: space-between;
  color: var(--user-text-dim);
  font-size: 12px;
  font-family: 'Space Grotesk', monospace;
  font-weight: 600;
}
.update-warning {
  color: #f87171;
  font-size: 13px;
  margin-top: 15px;
  font-weight: 500;
  text-align: center;
  animation: pulseWarning 2s infinite;
}

.update-btn {
  width: fit-content !important;
  min-width: 240px !important;
  height: 60px !important;
  padding: 0 40px !important;
  font-size: 17px !important;
  font-weight: 700 !important;
  margin: 0 auto !important;
  display: flex !important;
  align-items: center !important;
  justify-content: center !important;
  border-radius: 30px !important;
  gap: 12px !important;
  background: linear-gradient(
    135deg,
    var(--user-primary) 0%,
    var(--user-bg-top) 100%
  ) !important;
  color: white !important;
  border: none !important;
  cursor: pointer !important;
  transition: all 0.4s cubic-bezier(0.175, 0.885, 0.32, 1.275) !important;
}
.update-btn:hover {
  transform: scale(1.05) translateY(-3px) !important;
  box-shadow: 0 15px 30px var(--user-glow) !important;
}
.update-btn:active {
  transform: scale(0.98) !important;
}

@keyframes windBackwards {
  from {
    transform: translateX(300px);
    opacity: 0;
  }
  50% {
    opacity: 1;
  }
  to {
    transform: translateX(-100px);
    opacity: 0;
  }
}
@keyframes morphReveal {
  from {
    opacity: 0;
    transform: scaleX(0.5);
    filter: blur(5px);
  }
  to {
    opacity: 1;
    transform: scaleX(1);
    filter: blur(0);
  }
}
.update-card small {
  color: var(--user-text-dim);
  opacity: 0.8;
  display: block;
}

@keyframes nitro {
  from {
    transform: translateX(-100%);
  }
  to {
    transform: translateX(100%);
  }
}
@keyframes morphIn {
  from {
    opacity: 0;
    transform: translateY(10px) scale(0.95);
  }
  to {
    opacity: 1;
    transform: translateY(0) scale(1);
  }
}
@keyframes pulseWarning {
  0%,
  100% {
    opacity: 1;
  }
  50% {
    opacity: 0.6;
  }
}
.sidebar-nav {
  display: flex;
  flex-direction: column;
  gap: 6px;
  margin-bottom: 24px;
}
.sidebar-user-badge {
  display: flex;
  align-items: center;
  justify-content: space-between;
  background: var(--user-bg-base);
  border: 1px solid var(--user-border);
  border-radius: 10px;
  padding: 8px 10px;
  margin-bottom: 14px;
  font-size: 12px;
  color: #dbe7f5;
}
/* Interruptor «Apagar al terminar»: misma caja que la insignia del usuario.
   Armado toma el color de acento; con cuenta atrás pasa a ámbar y parpadea el
   detalle, que es lo urgente de ver. */
.sidebar-shutdown {
  display: flex;
  flex-direction: column;
  gap: 1px;
  background: var(--user-bg-base);
  border: 1px solid var(--user-border);
  border-radius: 10px;
  padding: 8px 10px;
  margin-bottom: 14px;
  font-size: 12px;
  color: #dbe7f5;
  transition:
    border-color 0.25s,
    box-shadow 0.25s;
}
/* Primera fila: icono + título a la izquierda y switch a la derecha. El
   centrado vertical va aquí, así el switch queda a la altura del título y
   el subtexto de estado (fila aparte) no lo desplaza hacia el medio. */
.sidebar-shutdown .shutdown-row {
  display: flex;
  align-items: center;
  justify-content: space-between;
  gap: 10px;
}
.sidebar-shutdown .shutdown-info {
  display: flex;
  /* El icono se centra con las dos líneas del título, igual que el switch. */
  align-items: center;
  gap: 8px;
  min-width: 0;
  color: var(--user-text-dim);
  transition: color 0.25s;
}
.sidebar-shutdown .shutdown-text {
  display: flex;
  flex-direction: column;
  min-width: 0;
}
.sidebar-shutdown .shutdown-label {
  font-weight: 600;
  /* Sin nowrap: la caja no da para el texto + el interruptor en una sola
     línea (el sidebar siempre mide 230px), y con nowrap la cola del texto se
     metía por debajo del switch. Mejor dos líneas dentro de su columna. */
  white-space: normal;
  line-height: 1.25;
}
.sidebar-shutdown .shutdown-sub {
  font-size: 10px;
  color: var(--user-text-dim);
  white-space: normal;
  line-height: 1.3;
  /* Icono (15px) + hueco (8px): el subtexto arranca bajo el texto del
     título, no bajo el icono. */
  padding-left: 23px;
}
.sidebar-shutdown.armed {
  border-color: var(--user-primary);
}
.sidebar-shutdown.armed .shutdown-info {
  color: var(--user-primary);
}
.sidebar-shutdown.pending {
  border-color: #d97706;
  box-shadow: 0 0 12px rgba(217, 119, 6, 0.35);
}
.sidebar-shutdown.pending .shutdown-info {
  color: #f59e0b;
}
.sidebar-shutdown.pending .shutdown-sub {
  color: #fbbf24;
  animation: pulseWarning 1s infinite;
}
/* Botones de notificación: solo icono y uno junto al otro, porque el hueco no
   da para más. Apagado queda tenue; encendido toma el color de acento, como la
   tarjeta de apagado armada. El tooltip (title) dice qué es y si está activo. */
.sidebar-notifications {
  display: flex;
  gap: 6px;
  margin-bottom: 14px;
}
.sidebar-toggle {
  flex: 1;
  display: flex;
  align-items: center;
  justify-content: center;
  padding: 9px 0;
  background: var(--user-bg-base);
  border: 1px solid var(--user-border);
  border-radius: 10px;
  color: var(--user-text-dim);
  cursor: pointer;
  transition:
    border-color 0.25s,
    box-shadow 0.25s,
    color 0.25s;
}
/* El hover se tiene que notar: icono al color de acento y fondo tenue, como
   las entradas del menú. El botón encendido ya va en acento, así que ahí es
   el fondo el que marca que el cursor está encima. */
.sidebar-toggle:hover {
  border-color: var(--user-primary);
  background: var(--user-surface-light);
  color: var(--user-primary);
}
.sidebar-toggle.armed {
  border-color: var(--user-primary);
  color: var(--user-primary);
}
.sidebar-toggle:focus-visible {
  outline: none;
  border-color: var(--user-primary);
  box-shadow: 0 0 0 3px var(--user-glow);
}
.sidebar-user-badge .user-info {
  display: flex;
  align-items: center;
  gap: 6px;
  min-width: 0;
  overflow: hidden;
}
.sidebar-user-badge .user-icon {
  color: #39db9a;
  flex: none;
}
.sidebar-user-badge .user-name {
  white-space: nowrap;
  overflow: hidden;
  text-overflow: ellipsis;
  font-weight: 600;
}
.sidebar-user-badge .logout-btn {
  background: transparent;
  border: 0;
  color: #e88888;
  cursor: pointer;
  display: grid;
  place-items: center;
  padding: 4px;
  border-radius: 6px;
  flex: none;
}
.sidebar-user-badge .logout-btn:hover {
  background: #3d171d;
  color: #ff9e9e;
}

/* Estilos para Ajustes y Selector de Color */
.content-grid-single {
  display: grid;
  grid-template-columns: 1fr;
  gap: 18px;
  animation: riseIn 0.55s ease both;
}
.settings-panel-full {
  padding: 30px;
}
.settings-group {
  display: flex;
  flex-direction: column;
  gap: 15px;
  min-width: 0;
}
.settings-actions {
  display: flex;
  flex-wrap: wrap;
  gap: 8px;
  margin-top: 22px;
}
.settings-actions .clear-history-button,
.settings-actions .save-button {
  width: 100%;
  margin-top: 0;
  flex: 1;
}
.clear-history-button {
  width: 100%;
  margin-top: 22px;
  padding: 11px;
  border: 1px solid #6e3942;
  border-radius: 10px;
  background: rgba(125, 48, 61, 0.16);
  color: #ffadb5;
  cursor: pointer;
  display: flex;
  align-items: center;
  justify-content: center;
  gap: 8px;
  font-size: 12px;
}
.clear-history-button:hover {
  background: rgba(125, 48, 61, 0.3);
  border-color: #a95663;
}
/* Los dos bloques de color (acento y loader) van ahora en columnas dentro de
   la seccion plegable de temas, asi que ya no necesitan abarcar dos filas. */
.color-group {
  padding-top: 5px;
}
/* El grupo de colores lleva sus propios subtítulos, así que el título del
   bloque no necesita el hueco de abajo que usan los demás ajustes. */
.color-group .setting-label {
  margin-bottom: 0;
}
.color-selector-container {
  display: flex;
  flex-direction: column;
  gap: 12px;
  margin: 0;
}
.color-row {
  display: flex;
  gap: 12px;
  flex-wrap: wrap;
}
.color-dot {
  width: 28px;
  height: 28px;
  border-radius: 50%;
  border: none;
  cursor: pointer;
  padding: 0;
  transition: all 0.2s cubic-bezier(0.175, 0.885, 0.32, 1.275);
  position: relative;
  overflow: hidden;
}
.color-dot:hover {
  transform: scale(1.15);
}
.color-dot.active {
  transform: scale(1.1);
  box-shadow:
    0 0 0 3px var(--user-bg-base),
    0 0 0 5px var(--user-primary),
    0 0 15px var(--user-glow);
  z-index: 2;
}
.gradient-dot {
  position: relative;
}

/* Punto de un tema del panel (ids 16+) en la fila del loader. Lleva el mismo
   aro interior que la muestra de los botones de tema, que es lo que hace que
   el degradado se lea como una moneda y no como una mancha. Va después de
   .color-dot.active para poder sumar el aro al resalte del seleccionado. */
.theme-dot {
  box-shadow: inset 0 0 0 1px rgba(255, 255, 255, 0.12);
}
.theme-dot.active {
  box-shadow:
    inset 0 0 0 1px rgba(255, 255, 255, 0.12),
    0 0 0 3px var(--user-bg-base),
    0 0 0 5px var(--user-primary),
    0 0 15px var(--user-glow);
}

/* Separa un bloque entero de ajustes del anterior (el color del loader del
   color de acento). */
.separate-section {
  margin-top: 24px;
  border-top: 1px solid var(--user-border);
  padding-top: 18px;
}

/* Título de cada grupo de colores dentro de un bloque: "Telegram" para los
   0-15 y "Colores temáticos" para los propios del panel. Es una etiqueta de
   procedencia, más discreta que el título del bloque. El margen de abajo es
   negativo para recortar parte del gap de 15px del grupo: el subtítulo tiene
   que quedar pegado a SUS colores, no a mitad de camino entre los dos bloques. */
.color-group-title {
  display: block;
  font-size: 11px;
  font-weight: 700;
  letter-spacing: 0.05em;
  text-transform: uppercase;
  color: var(--user-text-dim);
  margin: 4px 0 -9px;
}
.themes-list {
  display: flex;
  flex-wrap: wrap;
  gap: 10px;
  margin: 0;
}
.theme-chip {
  display: flex;
  align-items: center;
  gap: 9px;
  padding: 7px 13px 7px 8px;
  border-radius: 999px;
  border: 1px solid var(--user-border);
  background: var(--user-surface-light);
  color: var(--user-text-dim);
  font: 600 12px 'DM Sans';
  cursor: pointer;
  transition: all 0.2s cubic-bezier(0.175, 0.885, 0.32, 1.275);
}
.theme-chip:hover {
  transform: translateY(-2px);
  border-color: var(--user-border-light);
  color: #eef7ff;
}
.theme-chip.active {
  color: #eef7ff;
  border-color: var(--user-primary);
  box-shadow:
    0 0 0 1px var(--user-primary),
    0 6px 18px var(--user-glow);
}
.theme-swatch {
  width: 22px;
  height: 22px;
  border-radius: 50%;
  flex: none;
  box-shadow: inset 0 0 0 1px rgba(255, 255, 255, 0.12);
}
.reset-button-alt {
  background: var(--user-surface-light);
  border: 1px solid var(--user-border);
  color: var(--user-text-dim);
  padding: 10px 16px;
  border-radius: 10px;
  font-size: 12px;
  font-weight: 600;
  cursor: pointer;
  display: flex;
  align-items: center;
  gap: 8px;
  width: fit-content;
  transition: all 0.2s;
}
.reset-button-alt:hover {
  background: var(--user-icon-bg);
  color: var(--user-accent);
  border-color: var(--user-primary);
}

.action-btn-mini {
  background: var(--user-surface-light);
  border: 1px solid var(--user-border);
  color: var(--user-text-dim);
  padding: 6px 10px;
  border-radius: 8px;
  font-size: 11px;
  font-weight: 600;
  cursor: pointer;
  display: flex;
  align-items: center;
  gap: 6px;
  transition: all 0.2s;
}
.action-btn-mini:hover {
  background: var(--user-icon-bg);
  color: var(--user-accent);
  border-color: var(--user-primary);
}
.action-btn-mini.danger:hover {
  background: rgba(125, 48, 61, 0.3);
  border-color: #a95663;
  color: #ffadb5;
}

/* --- Ajustes plegables ---------------------------------------------------- */
/* Cada apartado de Ajustes es un <section> con su cabecera-botón. El cuerpo va
   con v-show, no con v-if: se oculta sin desmontar nada, así abrir y cerrar no
   vuelve a montar los selectores de color (que son muchos botones). Estilos en
   components/AppAccordion.vue (propios) y views/SettingsView.vue (envoltorio
   y columnas del contenido). */

/* Fila de exportar / importar / limpiar historial: botones del ancho de su
   texto, no estirados como estaban cuando eran las acciones del panel. */
.data-actions {
  margin-top: 0;
  flex-wrap: wrap;
}
.data-actions .clear-history-button {
  width: auto;
  flex: 0 0 auto;
  margin-top: 0;
  padding: 10px 16px;
  font-weight: 600;
}

/* Botón de guardar: círculo flotante abajo a la derecha, solo con el icono.
   Los ajustes se guardan solos de todas formas; esto es para forzarlo. Conserva
   la clase .save-button para que los temas lo sigan pintando como suyo. */
.save-button.save-fab {
  position: fixed;
  right: 26px;
  bottom: 26px;
  width: 52px;
  height: 52px;
  padding: 0;
  margin: 0;
  gap: 0;
  border-radius: 50%;
  display: grid;
  place-items: center;
  z-index: 90;
  box-shadow: 0 10px 26px var(--user-glow);
}
.save-button.save-fab:hover:not(:disabled) {
  transform: translateY(-2px) scale(1.05);
}
.save-button.save-fab:active:not(:disabled) {
  transform: translateY(0) scale(1);
}
/* Hueco para que el botón flotante no tape el final del panel. */
.settings-view {
  padding-bottom: 78px;
}

@media (max-width: 720px) {
  .settings-panel-full {
    padding: 16px 14px;
  }
  .reset-button-alt {
    max-width: 100%;
    box-sizing: border-box;
  }
  .save-button.save-fab {
    right: 16px;
    bottom: 16px;
    width: 48px;
    height: 48px;
  }
}

/* Banner Informativo de Proxy */
.proxy-notice-card {
  display: flex;
  align-items: center;
  justify-content: space-between;
  gap: 16px;
  padding: 14px 20px;
  margin-bottom: 20px;
  border-radius: 14px;
  background: var(--user-surface, #1e293b);
  border: 1px solid var(--user-primary, var(--user-accent, #3b82f6));
  box-shadow:
    0 10px 30px rgba(0, 0, 0, 0.3),
    0 0 20px var(--user-glow, rgba(59, 130, 246, 0.2));
  animation: modalRise 0.3s ease-out;
}

.proxy-notice-content {
  display: flex;
  align-items: flex-start;
  gap: 12px;
}

.proxy-notice-icon {
  color: var(--user-primary, var(--user-accent, #3b82f6));
  flex-shrink: 0;
  margin-top: 2px;
}

.proxy-notice-body strong {
  display: block;
  font-size: 0.95rem;
  font-weight: 700;
  color: var(--user-text, #ffffff);
  margin-bottom: 2px;
}

.proxy-notice-body p {
  margin: 0;
  font-size: 0.88rem;
  color: var(--user-text-dim, #9ca3af);
  line-height: 1.4;
}

.proxy-notice-accept-btn {
  display: inline-flex;
  align-items: center;
  gap: 6px;
  padding: 8px 16px;
  border-radius: 10px;
  border: none;
  background: var(--user-primary, var(--user-accent, #3b82f6));
  color: #ffffff;
  font-size: 0.88rem;
  font-weight: 600;
  cursor: pointer;
  flex-shrink: 0;
  box-shadow: 0 4px 12px var(--user-glow, rgba(59, 130, 246, 0.3));
  transition: all 0.2s;
}

.proxy-notice-accept-btn:hover {
  filter: brightness(1.1);
  transform: translateY(-1px);
}
</style>
