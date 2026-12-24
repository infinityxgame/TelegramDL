<script setup>
import { computed, onBeforeUnmount, reactive, ref, watch } from 'vue'
import {
  Activity,
  ArrowUpRight,
  CardArchive,
  CardAudio,
  CardDocument,
  CardExecutable,
  CardFile,
  CardImage,
  CardSticker,
  CardVideo,
  CheckCircle2,
  Clock3,
  ExternalLink,
  Folder,
  Image,
  Loader2,
  MessageCircle,
  Menu,
  Pause,
  Play,
  RotateCcw,
  Search,
  Trash2,
  X
} from '../icons'
import { useI18n } from '../i18n'
import { useAuthToken } from '../composables/useAuthToken'

import AppButton from '../components/AppButton.vue'
import AppPill from '../components/AppPill.vue'
import AppPagination from '../components/AppPagination.vue'
import FfmpegHelpModal from '../components/FfmpegHelpModal.vue'

const { t, has } = useI18n()
const { authHeaders } = useAuthToken()

const props = defineProps({
  downloads: {
    type: Array,
    default: () => []
  },
  disk: {
    type: Object,
    default: null
  },
  settings: {
    type: Object,
    required: true
  },
  loading: {
    type: Boolean,
    default: false
  },
  // Descargas completadas y omitidas (por archivo ya existente) en esta
  // sesión: las manda el servidor, que solo cuenta desde su arranque, así que
  // no incluyen el historial restaurado.
  sessionCompleted: {
    type: Number,
    default: 0
  },
  sessionSkipped: {
    type: Number,
    default: 0
  },
  floodWaitCountdown: {
    type: Number,
    default: 0
  }
})

const emit = defineEmits([
  'start-download',
  'pause-download',
  'resume-download',
  'cancel-download',
  'retry-download',
  'delete-download',
  'open-file',
  'open-folder',
  'pause-all',
  'resume-all',
  'cancel-all',
  'reorder-downloads',
  'update:settings'
])

const inputUrl = ref('')
const unlockCallbacks = computed(
  () => props.settings?.unlock_callbacks !== false
)

const toggleUnlockCallbacks = () => {
  emit('update:settings', { unlock_callbacks: !unlockCallbacks.value })
}

// Mismo formato de tooltip que los interruptores del sidebar: nombre y estado.
const unlockCallbacksTip = computed(
  () =>
    `${t('downloads.unlockCallbacksLabel')} — ${
      unlockCallbacks.value ? t('sidebar.stateOn') : t('sidebar.stateOff')
    }`
)

const statusPriority = (status) =>
  ({
    downloading: 2,
    paused: 2,
    queued: 2,
    pending: 2
  })[status] || 1

const compareDownloads = (a, b) => {
  const sA = statusPriority(a.status)
  const sB = statusPriority(b.status)

  if (sA !== sB) return sB - sA

  // Para Activos/En cola (prioridad >= 2), orden de creación ascendente
  if (sA >= 2) {
    if ((a.created_at || 0) !== (b.created_at || 0)) {
      return (a.created_at || 0) - (b.created_at || 0)
    }
    // Para rangos (mismo JobID con la misma fecha), priorizar MessageID
    if (a.job_id && a.job_id === b.job_id) {
      if (a.message_id !== b.message_id) {
        return (a.message_id || 0) - (b.message_id || 0)
      }
    }
    // Desempate por MessageID para rangos
    return (a.message_id || 0) - (b.message_id || 0)
  }

  // Para Historial (prioridad 1), lo más reciente primero (updated_at)
  return (b.updated_at || 0) - (a.updated_at || 0)
}

const orderedDownloads = computed(() =>
  [...props.downloads].sort(compareDownloads)
)

const monitorDownloads = computed(() =>
  orderedDownloads.value.filter((item) =>
    ['downloading', 'paused', 'pending', 'queued'].includes(item.status)
  )
)

// --- Reordenar la cola por arrastre -------------------------------------------
// El orden de la lista es la prioridad real de descarga: el servidor ordena la
// cola por fecha de creación, así que al soltar se manda el nuevo orden de IDs
// y es el padre quien lo aplica (esta vista no muta las props).
const draggedId = ref(null)
const dragOverId = ref(null)

const onQueueDragStart = (id, event) => {
  draggedId.value = id
  if (event.dataTransfer) {
    event.dataTransfer.effectAllowed = 'move'
    event.dataTransfer.setData('text/plain', id)
  }
}

const onQueueDragOver = (id, event) => {
  if (draggedId.value === null) return
  event.preventDefault()
  dragOverId.value = id
}

const onQueueDragLeave = (id) => {
  if (dragOverId.value === id) dragOverId.value = null
}

const onQueueDragEnd = () => {
  draggedId.value = null
  dragOverId.value = null
}

const onQueueDrop = (targetId) => {
  const sourceId = draggedId.value
  onQueueDragEnd()
  if (sourceId === null || sourceId === targetId) return

  const ids = monitorDownloads.value.map((item) => item.id)
  const from = ids.indexOf(sourceId)
  const to = ids.indexOf(targetId)
  if (from === -1 || to === -1) return

  ids.splice(from, 1)
  ids.splice(to, 0, sourceId)
  emit('reorder-downloads', ids)
}

const handleStart = () => {
  const url = inputUrl.value.trim()
  if (!url) return
  emit('start-download', { url, unlockCallbacks: unlockCallbacks.value })
  inputUrl.value = ''
}

const activeDownloads = computed(() =>
  orderedDownloads.value.filter((item) =>
    ['downloading', 'paused'].includes(item.status)
  )
)

const pendingDownloads = computed(() =>
  orderedDownloads.value.filter((item) =>
    ['pending', 'queued'].includes(item.status)
  )
)

// --- Historial paginado -----------------------------------------------------
// Antes solo se veían las 15 últimas. Ahora está el historial completo, pero
// repartido en páginas para que la vista no crezca sin control.
const PAGE_SIZES = [5, 10, 15]
const DEFAULT_PAGE_SIZE = 10
const PAGE_SIZE_KEY = 'tgdl_historial_por_pagina'

// El tamaño elegido se recuerda en el navegador, como el color del loader. Se
// valida contra la lista porque el valor puede venir editado a mano.
const readSavedPageSize = () => {
  try {
    const saved = Number(localStorage.getItem(PAGE_SIZE_KEY))
    return PAGE_SIZES.includes(saved) ? saved : DEFAULT_PAGE_SIZE
  } catch {
    return DEFAULT_PAGE_SIZE
  }
}

const pageSize = ref(readSavedPageSize())
const historyPage = ref(1)

// Al cambiar el tamaño guardado además se persiste en el navegador: el
// reinicio de página lo hace AppPagination (v-model:size).
watch(pageSize, (size) => {
  try {
    localStorage.setItem(PAGE_SIZE_KEY, size)
  } catch (e) {
    console.error(e)
  }
})

// --- Orden del historial ----------------------------------------------------
// El orden por defecto es el más reciente primero. El elegido se recuerda en
// el navegador y se valida contra la lista, igual que el tamaño de página.
const HISTORY_SORTS = {
  newest: (a, b) => (b.updated_at || 0) - (a.updated_at || 0),
  oldest: (a, b) => (a.updated_at || 0) - (b.updated_at || 0),
  nameAsc: (a, b) =>
    (a.file_name || '').localeCompare(b.file_name || '', undefined, {
      numeric: true,
      sensitivity: 'base'
    }),
  nameDesc: (a, b) => HISTORY_SORTS.nameAsc(b, a),
  sizeDesc: (a, b) => (b.total_bytes || 0) - (a.total_bytes || 0),
  sizeAsc: (a, b) => (a.total_bytes || 0) - (b.total_bytes || 0),
  status: (a, b) =>
    (a.status || '').localeCompare(b.status || '') ||
    (b.updated_at || 0) - (a.updated_at || 0)
}
const HISTORY_SORT_KEYS = Object.keys(HISTORY_SORTS)
const DEFAULT_HISTORY_SORT = 'newest'
const HISTORY_SORT_STORAGE_KEY = 'tgdl_historial_orden'

const readSavedHistorySort = () => {
  try {
    const saved = localStorage.getItem(HISTORY_SORT_STORAGE_KEY)
    return HISTORY_SORT_KEYS.includes(saved) ? saved : DEFAULT_HISTORY_SORT
  } catch {
    return DEFAULT_HISTORY_SORT
  }
}

const historySort = ref(readSavedHistorySort())

// Al cambiar el orden la página actual deja de significar lo mismo: se vuelve
// a la primera, y se persiste la elección.
watch(historySort, (sort) => {
  historyPage.value = 1
  try {
    localStorage.setItem(HISTORY_SORT_STORAGE_KEY, sort)
  } catch (e) {
    console.error(e)
  }
})

const historyDownloads = computed(() =>
  orderedDownloads.value
    .filter((item) =>
      ['completed', 'skipped', 'failed', 'cancelled'].includes(item.status)
    )
    .sort(HISTORY_SORTS[historySort.value])
)

const recentDownloads = computed(() => {
  const start = (historyPage.value - 1) * pageSize.value
  return historyDownloads.value.slice(start, start + pageSize.value)
})

// El estado llega del backend; si apareciera uno sin traducción (p. ej.
// 'duplicate', que solo sirve para disparar el aviso y nunca se pinta) se
// muestra el valor crudo en vez de la clave.
const statusText = (status) =>
  has('downloads.status.' + status) ? t('downloads.status.' + status) : status

const formatFloodWaitTime = (seconds) => {
  if (seconds <= 0) return ''
  const m = Math.floor(seconds / 60)
  const s = seconds % 60
  if (m > 0) {
    return t('downloads.floodResumingIn', {
      m,
      s: s < 10 ? `0${s}` : s
    })
  }
  return t('downloads.floodResumingInSec', { s })
}

const progress = (item) =>
  Math.max(0, Math.min(100, Number(item.progress || 0)))

const hasActiveOrQueued = computed(() =>
  props.downloads.some((item) =>
    ['downloading', 'queued', 'pending'].includes(item.status)
  )
)

const allActivePaused = computed(() => {
  const activeItems = props.downloads.filter((item) =>
    ['downloading', 'queued', 'pending', 'paused'].includes(item.status)
  )
  return (
    activeItems.length > 0 &&
    activeItems.every((item) => item.status === 'paused')
  )
})

// Clasificación por extensión; los formatos menos comunes de cada categoría
// también entran para no caer en el icono genérico.
const KIND_EXTENSIONS = {
  video: [
    'mp4', 'mkv', 'mov', 'avi', 'webm', 'm4v', 'flv', 'wmv', 'mpg', 'mpeg',
    'mpe', 'mpv', 'm2v', 'ts', 'm2ts', 'mts', 'ogv', 'vob', '3gp', '3g2',
    'rm', 'rmvb', 'asf', 'divx', 'f4v', 'hevc', 'h264', 'h265'
  ],
  audio: [
    'mp3', 'm4a', 'm4b', 'wav', 'flac', 'ogg', 'oga', 'opus', 'aac', 'wma',
    'aiff', 'aif', 'alac', 'ape', 'mid', 'midi', 'amr', 'ac3', 'dts', 'mka'
  ],
  image: [
    'jpg', 'jpeg', 'png', 'webp', 'gif', 'bmp', 'tif', 'tiff', 'svg', 'heic',
    'heif', 'avif', 'ico', 'jfif', 'psd', 'raw', 'cr2', 'cr3', 'nef', 'arw',
    'dng', 'orf', 'rw2'
  ],
  executable: [
    'exe', 'msi', 'com', 'bat', 'cmd', 'scr', 'dll', 'sys', 'appx', 'msix',
    'msixbundle', 'appxbundle', 'apk', 'ipa', 'appimage', 'deb', 'rpm', 'run',
    'lnk'
  ],
  document: [
    'txt', 'pdf', 'doc', 'docx', 'dot', 'rtf', 'odt', 'ods', 'xls', 'xlsx',
    'xlsm', 'ppt', 'pptx', 'pptm', 'pps', 'ppsx', 'csv', 'tsv', 'md',
    'markdown', 'epub', 'mobi', 'azw', 'azw3', 'djvu', 'tex', 'log', 'ini',
    'cfg', 'conf', 'yaml', 'yml', 'json', 'xml', 'html', 'htm', 'css', 'scss',
    'less', 'js', 'mjs', 'ts', 'jsx', 'tsx', 'vue', 'go', 'py', 'java', 'c',
    'cpp', 'h', 'hpp', 'cs', 'php', 'rb', 'rs', 'sh', 'sql'
  ],
  archive: [
    'zip', 'rar', '7z', 'tar', 'gz', 'bz2', 'xz', 'tgz', 'tbz', 'tbz2', 'txz',
    'zst', 'lz', 'lzma', 'lz4', 'cab', 'ace', 'arj', 'sit', 'sitx', 'iso',
    'jar', 'war', 'ear'
  ]
}

const EXTENSION_KIND = new Map(
  Object.entries(KIND_EXTENSIONS).flatMap(([kind, exts]) =>
    exts.map((ext) => [ext, kind])
  )
)

const KIND_ICONS = {
  video: CardVideo,
  audio: CardAudio,
  image: CardImage,
  executable: CardExecutable,
  sticker: CardSticker,
  document: CardDocument,
  archive: CardArchive,
  file: CardFile
}

const fileExt = (item) => {
  const name = String(item.file_name || '')
  const dot = name.lastIndexOf('.')
  if (dot === -1 || dot === name.length - 1) return ''
  return name.slice(dot + 1).toLowerCase()
}

const fileKind = (item) => {
  // El backend ya clasifica fotos, videos, audio y stickers; se usa primero
  // para que un sticker .webp o .webm no se confunda con imagen o video.
  const backendKind = String(item.kind || '').toLowerCase()
  if (backendKind === 'sticker') return 'sticker'
  if (backendKind === 'video') return 'video'
  if (backendKind === 'song' || backendKind === 'audio') return 'audio'
  if (backendKind === 'photo') return 'image'

  const ext = fileExt(item)
  if (ext === 'tgs') return 'sticker'
  return EXTENSION_KIND.get(ext) || 'file'
}

const fileKindIcon = (item) => KIND_ICONS[fileKind(item)] || CardFile

const fileExtension = (item) => {
  const name = String(item.file_name || '')
  const ext = name.includes('.') ? name.split('.').pop() : ''
  return ext ? ext.toUpperCase() : 'FILE'
}

// --- Miniaturas del historial -----------------------------------------------
// El servidor genera y cachea JPEG con ffmpeg; aquí se piden con el token y se
// convierten en blob URLs para no exponer la API en un <img> sin cabeceras.
const thumbnailsEnabled = computed(
  () => props.settings?.thumbnails_enabled === true
)

const thumbnailUrls = reactive(new Map())
const thumbnailMisses = new Set()
const thumbnailQueue = []
const activeThumbnails = new Map()
const THUMBNAIL_LOADS = 2
const THUMBNAIL_RETRY_DELAY = 200
const THUMBNAIL_RETRY_MAX = 20
let activeThumbnailLoads = 0
let thumbnailEpoch = 0
let thumbnailRetryTimer = null
let thumbnailRetryAttempts = 0
let thumbnailsDisposed = false

const thumbnailsTip = computed(
  () =>
    `${t('downloads.thumbnailsLabel')} — ${
      thumbnailsEnabled.value ? t('sidebar.stateOn') : t('sidebar.stateOff')
    }`
)

// Etiqueta visible del botón: indica la acción que realizará al pulsarlo.
const thumbnailsButtonLabel = computed(() =>
  thumbnailsEnabled.value
    ? t('downloads.thumbnailsHide')
    : t('downloads.thumbnailsShow')
)

const canShowThumbnail = (item) =>
  ['completed', 'skipped'].includes(item.status) &&
  Boolean(String(item.file_path || '').trim()) &&
  ['video', 'audio', 'image'].includes(fileKind(item))

const revokeThumbnail = (id) => {
  const url = thumbnailUrls.get(id)
  if (!url) return
  URL.revokeObjectURL(url)
  thumbnailUrls.delete(id)
}

const clearThumbnails = () => {
  thumbnailEpoch += 1
  thumbnailQueue.length = 0
  clearTimeout(thumbnailRetryTimer)
  thumbnailRetryTimer = null
  thumbnailRetryAttempts = 0
  for (const url of thumbnailUrls.values()) URL.revokeObjectURL(url)
  thumbnailUrls.clear()
  thumbnailMisses.clear()
}

// El servidor devuelve 409 mientras el ajuste aún no se ha guardado. No se
// marca el elemento como sin miniatura: se reintenta en unos milisegundos.
const scheduleThumbnailRetry = (epoch) => {
  if (
    thumbnailRetryTimer ||
    thumbnailsDisposed ||
    epoch !== thumbnailEpoch ||
    thumbnailRetryAttempts >= THUMBNAIL_RETRY_MAX
  ) {
    return
  }
  thumbnailRetryAttempts += 1
  thumbnailRetryTimer = setTimeout(() => {
    thumbnailRetryTimer = null
    if (
      thumbnailsDisposed ||
      epoch !== thumbnailEpoch ||
      !thumbnailsEnabled.value
    ) {
      return
    }
    syncThumbnails(true, recentDownloads.value)
  }, THUMBNAIL_RETRY_DELAY)
}

const loadThumbnail = async (item, epoch) => {
  try {
    const response = await fetch(
      `/api/downloads/thumbnail?id=${encodeURIComponent(item.id)}`,
      { headers: { ...authHeaders() } }
    )
    if (response.status === 409) {
      scheduleThumbnailRetry(epoch)
      return
    }
    if (response.status === 204 || response.status === 404) {
      thumbnailMisses.add(item.id)
      return
    }
    if (response.status === 401 || response.status === 403) {
      thumbnailMisses.add(item.id)
      console.error('Thumbnail request was not authorized:', response.status)
      return
    }
    if (!response.ok) {
      throw new Error(`${response.status} ${response.statusText}`)
    }
    const blob = await response.blob()
    if (!blob.size) return
    if (
      thumbnailsDisposed ||
      epoch !== thumbnailEpoch ||
      !thumbnailsEnabled.value ||
      !recentDownloads.value.some((entry) => entry.id === item.id)
    ) {
      return
    }
    const url = URL.createObjectURL(blob)
    revokeThumbnail(item.id)
    thumbnailUrls.set(item.id, url)
  } catch (err) {
    console.error('Error loading thumbnail:', err)
  } finally {
    if (activeThumbnails.get(item.id) === epoch) {
      activeThumbnails.delete(item.id)
    }
  }
}

const pumpThumbnailQueue = () => {
  while (
    !thumbnailsDisposed &&
    activeThumbnailLoads < THUMBNAIL_LOADS &&
    thumbnailQueue.length
  ) {
    const job = thumbnailQueue.shift()
    if (job.epoch !== thumbnailEpoch || !thumbnailsEnabled.value) continue
    if (activeThumbnails.get(job.item.id) === job.epoch) continue
    if (thumbnailUrls.has(job.item.id) || thumbnailMisses.has(job.item.id)) {
      continue
    }
    activeThumbnails.set(job.item.id, job.epoch)
    activeThumbnailLoads += 1
    loadThumbnail(job.item, job.epoch).finally(() => {
      activeThumbnailLoads -= 1
      pumpThumbnailQueue()
    })
  }
}

const enqueueThumbnail = (item) => {
  if (thumbnailUrls.has(item.id) || thumbnailMisses.has(item.id)) return
  if (activeThumbnails.get(item.id) === thumbnailEpoch) return
  if (
    thumbnailQueue.some(
      (job) => job.epoch === thumbnailEpoch && job.item.id === item.id
    )
  ) {
    return
  }
  thumbnailQueue.push({ item, epoch: thumbnailEpoch })
  pumpThumbnailQueue()
}

const syncThumbnails = (enabled, items) => {
  if (!enabled) {
    clearThumbnails()
    return
  }
  const visibleIds = new Set(items.map((item) => item.id))
  for (const id of [...thumbnailUrls.keys()]) {
    if (!visibleIds.has(id)) revokeThumbnail(id)
  }
  for (let i = thumbnailQueue.length - 1; i >= 0; i -= 1) {
    if (!visibleIds.has(thumbnailQueue[i].item.id)) thumbnailQueue.splice(i, 1)
  }
  for (const item of items) {
    if (canShowThumbnail(item)) enqueueThumbnail(item)
  }
}

watch(
  () => [thumbnailsEnabled.value, recentDownloads.value],
  ([enabled, items]) => syncThumbnails(enabled, items),
  { immediate: true }
)

const thumbnailBusy = ref(false)
const ffmpegHelpOpen = ref(false)
const ffmpegPlatform = ref('')

const toggleThumbnails = async () => {
  if (thumbnailBusy.value) return
  if (thumbnailsEnabled.value) {
    emit('update:settings', { thumbnails_enabled: false })
    return
  }
  thumbnailBusy.value = true
  try {
    const response = await fetch('/api/thumbnails/status', {
      headers: { ...authHeaders() }
    })
    const data = await response.json().catch((parseErr) => {
      console.error('Could not parse ffmpeg status response:', parseErr)
      return {}
    })
    if (!response.ok) {
      throw new Error(data.detail || data.error || t('common.serverError'))
    }
    if (data.ffmpeg_available !== true) {
      ffmpegPlatform.value = data.platform || ''
      ffmpegHelpOpen.value = true
      return
    }
    emit('update:settings', { thumbnails_enabled: true })
  } catch (err) {
    console.error('Error checking ffmpeg availability:', err)
  } finally {
    thumbnailBusy.value = false
  }
}

onBeforeUnmount(() => {
  thumbnailsDisposed = true
  clearThumbnails()
})
</script>

<template>
<div class="downloads-view or-downloads-view">
 <section class="or-download-composer">
  <div class="or-composer-copy"><span class="or-kicker">{{t('downloads.heroKicker')}}</span><h2>{{t('downloads.heroTitle')}}</h2><p>{{t('downloads.heroText')}}</p></div>
  <div class="or-composer-controls"><div class="or-link-input"><Search :size="17"/><input v-model="inputUrl" :placeholder="t('downloads.inputPlaceholder')" :aria-label="t('downloads.inputAria')" @keyup.enter="handleStart"/></div><button type="button" class="download-unlock-toggle or-ephemeral-toggle" :class="{active:unlockCallbacks}" :title="unlockCallbacksTip" :aria-label="t('downloads.unlockCallbacksLabel')" :aria-pressed="unlockCallbacks" @click="toggleUnlockCallbacks"><MessageCircle :size="17"/></button><AppButton variant="primary" :loading="loading" :disabled="!inputUrl.trim()" @click="handleStart">{{loading?t('downloads.adding'):t('downloads.start')}}<ArrowUpRight :size="17"/></AppButton></div>
  <small class="or-composer-hint">{{t('downloads.rangeHint')}}</small>
 </section>
 <section class="or-session-stats"><article class="or-session-stat-card"><span>{{t('downloads.statActive')}}</span><strong>{{activeDownloads.length}}</strong></article><article class="or-session-stat-card"><span>{{t('downloads.statQueued')}}</span><strong>{{pendingDownloads.length}}</strong></article><article class="or-session-stat-card"><span>{{t('downloads.statCompleted')}}</span><strong>{{sessionCompleted}}</strong></article><article class="or-session-stat-card"><span>{{t('downloads.statSkipped')}}</span><strong>{{sessionSkipped}}</strong></article></section><section v-if="disk" class="or-session-disk"><div class="or-session-disk-track"><i :style="{width:disk.percent+'%'}"></i></div><div class="or-session-disk-label"><span>{{t('downloads.diskLabel',{total:disk.total_str,free:disk.projected_free_str})}}</span><strong>{{disk.percent}}%</strong></div></section>
 <div v-if="floodWaitCountdown>0" class="flood-alert-banner"><div class="flood-alert-icon"><Clock3 :size="20"/></div><div class="flood-alert-body"><h3>{{t('downloads.floodBannerTitle')}}</h3><p>{{t('downloads.floodBannerText')}}</p></div><div class="flood-alert-timer"><span>{{t('downloads.floodCountdown')}}</span><strong>{{formatFloodWaitTime(floodWaitCountdown)}}</strong></div></div>
 <section class="or-pipeline-section">
  <div class="or-section-heading"><div><span class="or-kicker">{{t('downloads.monitorKicker')}}</span><h2>{{t('downloads.monitorTitle')}}</h2></div><div class="or-section-actions"><AppPill>{{t('downloads.tasksPill',{n:activeDownloads.length+pendingDownloads.length})}}</AppPill><AppButton v-if="hasActiveOrQueued||allActivePaused" variant="secondary" size="sm" @click="allActivePaused?emit('resume-all'):emit('pause-all')"><component :is="allActivePaused?Play:Pause" :size="13"/>{{allActivePaused?t('downloads.resumeAll'):t('downloads.pauseAll')}}</AppButton><AppButton v-if="activeDownloads.length||pendingDownloads.length" variant="secondary" size="sm" tone="danger" @click="emit('cancel-all')"><X :size="13"/>{{t('downloads.cancelAll')}}</AppButton></div></div>
  <div v-if="!monitorDownloads.length" class="or-pipeline-empty"><span><Activity :size="27"/></span><strong>{{t('downloads.emptyTitle')}}</strong><small>{{t('downloads.emptySub')}}</small></div>
  <div v-else class="or-pipeline-grid">
   <article v-for="item in monitorDownloads" :key="item.id" class="or-download-card" :class="['kind-'+fileKind(item),{'is-dragging':draggedId===item.id,'is-drag-over':dragOverId===item.id}]" @dragover="onQueueDragOver(item.id,$event)" @dragleave="onQueueDragLeave(item.id)" @drop="onQueueDrop(item.id)">
    <div class="or-card-visual"><span class="or-file-kind">{{fileExtension(item)}}</span><span class="or-progress-ring" :style="{ '--progress': progress(item) + '%' }"><b>{{progress(item).toFixed(0)}}%</b></span><span class="or-card-source">{{statusText(item.status)}}</span><button v-if="monitorDownloads.length>1" type="button" class="or-drag-handle" :title="t('downloads.reorderTip')" :aria-label="t('downloads.reorderTip')" draggable="true" @dragstart="onQueueDragStart(item.id,$event)" @dragend="onQueueDragEnd"><Menu :size="14"/></button></div>
    <div class="or-card-content"><strong class="or-card-name" :title="item.file_name">{{item.file_name}}</strong><span class="or-card-size">{{item.current_str}} / {{item.total_str}}</span><div class="or-card-meta"><span><Activity :size="12"/>{{item.speed||'—'}}</span><span v-if="item.status==='downloading'&&item.eta"><Clock3 :size="12"/>{{item.eta}}</span><span v-else>{{statusText(item.status)}}</span></div><span v-if="item.error" class="or-card-error" :title="item.error">{{item.error}}</span><div class="or-card-actions"><button v-if="['downloading','queued','pending'].includes(item.status)" type="button" :title="t('downloads.pause')" @click="emit('pause-download',item.id)"><Pause :size="14"/></button><button v-if="item.status==='paused'" type="button" :title="t('downloads.resume')" @click="emit('resume-download',item.id)"><Play :size="14"/></button><button type="button" class="danger" :title="t('downloads.cancel')" @click="emit('cancel-download',item.id)"><X :size="14"/></button></div></div>
    <span v-if="floodWaitCountdown>0&&['downloading','queued'].includes(item.status)" class="or-card-flood">FLOOD_WAIT · {{floodWaitCountdown}}s</span>
   </article>
  </div>
 </section>
 <section class="or-collection-section"><div class="or-section-heading"><div><span class="or-kicker">{{t('downloads.historyKicker')}}</span><h2>{{t('downloads.historyTitle')}}</h2></div><div class="or-section-actions"><button type="button" class="or-thumbnail-toggle" :class="{active:thumbnailsEnabled}" :title="thumbnailsTip" :aria-label="thumbnailsButtonLabel" :aria-pressed="thumbnailsEnabled" :disabled="thumbnailBusy" @click="toggleThumbnails"><Loader2 v-if="thumbnailBusy" :size="16" class="or-thumbnail-spin"/><Image v-else :size="16"/><span>{{thumbnailsButtonLabel}}</span></button><select v-model="historySort" class="pager-select" :title="t('downloads.sortLabel')" :aria-label="t('downloads.sortLabel')"><option v-for="key in HISTORY_SORT_KEYS" :key="key" :value="key">{{t('downloads.sort.'+key)}}</option></select><AppPill>{{t('downloads.historyTotal',{n:historyDownloads.length})}}</AppPill></div></div>
  <div v-if="!recentDownloads.length" class="or-collection-empty">{{t('downloads.historyEmpty')}}</div>
  <div v-else class="or-collection-grid"><article v-for="item in recentDownloads" :key="item.id" class="or-history-card" :class="['kind-'+fileKind(item),item.status]"><div class="or-history-art" :class="{'has-thumbnail':Boolean(thumbnailUrls.get(item.id))}"><img v-if="thumbnailUrls.get(item.id)" class="or-history-thumb" :src="thumbnailUrls.get(item.id)" alt="" loading="lazy" decoding="async"/><template v-else><span>{{fileExtension(item)}}</span><component :is="fileKindIcon(item)" :size="31"/></template><i v-if="item.status==='completed'"><CheckCircle2 :size="17"/></i></div><div class="or-history-info"><strong :title="item.file_name">{{item.file_name}}</strong><span>{{item.total_str}}</span><span class="or-history-status">{{item.error&&item.error.includes('FLOOD_WAIT')?'FLOOD_WAIT':statusText(item.status)}}</span></div><div class="or-history-actions"><button v-if="['completed','skipped'].includes(item.status)" type="button" :title="t('downloads.openFolder')" @click="emit('open-folder',item)"><Folder :size="14"/></button><button v-if="item.status==='completed'" type="button" :title="t('downloads.openFile')" @click="emit('open-file',item)"><ExternalLink :size="14"/></button><button v-if="['failed','cancelled'].includes(item.status)" type="button" :title="t('downloads.retryDownload')" @click="emit('retry-download',item)"><RotateCcw :size="14"/></button><button v-if="['completed','failed','cancelled','skipped'].includes(item.status)" type="button" class="danger" :title="t('downloads.deleteEntry')" @click="emit('delete-download',item)"><Trash2 :size="14"/></button></div></article></div>
  <AppPagination v-if="historyDownloads.length" v-model:page="historyPage" v-model:size="pageSize" :total="historyDownloads.length" :sizes="PAGE_SIZES"/>
 </section>
 <FfmpegHelpModal :show="ffmpegHelpOpen" :platform="ffmpegPlatform" @close="ffmpegHelpOpen=false"/>
</div>
</template>
