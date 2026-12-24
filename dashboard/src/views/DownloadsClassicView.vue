<script setup>
import { computed, ref, watch } from 'vue'
import {
  Activity,
  ArrowUpRight,
  CheckCircle2,
  Clock3,
  ExternalLink,
  FileCheck,
  FileDown,
  Folder,
  Gauge,
  MessageCircle,
  Menu,
  Pause,
  Play,
  RotateCcw,
  Trash2,
  X
} from '../icons'
import { useI18n } from '../i18n'
import { fileExtension, fileKind, fileKindIcon } from '../utils/fileKind'

import AppButton from '../components/AppButton.vue'
import AppPill from '../components/AppPill.vue'
import AppPagination from '../components/AppPagination.vue'

const { t, has } = useI18n()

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
</script>

<template>
  <div class="downloads-view">
    <!-- Hero Card / Formulario de Descarga -->
    <section class="hero-card">
      <div class="hero-copy">
        <span class="hero-kicker">{{ t('downloads.heroKicker') }}</span>
        <h2>{{ t('downloads.heroTitle') }}</h2>
        <p>{{ t('downloads.heroText') }}</p>
      </div>
      <div class="download-form">
        <input
          v-model="inputUrl"
          :placeholder="t('downloads.inputPlaceholder')"
          :aria-label="t('downloads.inputAria')"
          @keyup.enter="handleStart"
        />

        <button
          type="button"
          class="download-unlock-toggle"
          :class="{ active: unlockCallbacks }"
          :title="unlockCallbacksTip"
          :aria-label="t('downloads.unlockCallbacksLabel')"
          :aria-pressed="unlockCallbacks"
          @click="toggleUnlockCallbacks"
        >
          <span class="download-unlock-toggle-icon">
            <MessageCircle :size="18" />
          </span>
        </button>

        <AppButton
          variant="primary"
          :loading="loading"
          :disabled="!inputUrl.trim()"
          @click="handleStart"
        >
          <span>
            {{ loading ? t('downloads.adding') : t('downloads.start') }}
          </span>
          <ArrowUpRight :size="18" />
        </AppButton>
      </div>
      <small class="form-hint">{{ t('downloads.rangeHint') }}</small>
    </section>

    <!-- Métricas y Estadísticas -->
    <section class="stats-grid">
      <div class="stat-card">
        <span class="stat-icon blue"><Activity :size="19" /></span>
        <div>
          <span class="stat-label">{{ t('downloads.statActive') }}</span>
          <strong>{{ activeDownloads.length }}</strong>
          <small>{{
            t('downloads.statActiveSub', {
              n: settings.max_concurrent_downloads
            })
          }}</small>
        </div>
      </div>
      <div class="stat-card">
        <span class="stat-icon amber"><Clock3 :size="19" /></span>
        <div>
          <span class="stat-label">{{ t('downloads.statQueued') }}</span>
          <strong>{{ pendingDownloads.length }}</strong>
          <small>{{ t('downloads.statQueuedSub') }}</small>
        </div>
      </div>
      <div class="stat-card">
        <span class="stat-icon green"><CheckCircle2 :size="19" /></span>
        <div>
          <span class="stat-label">{{ t('downloads.statCompleted') }}</span>
          <strong>{{ sessionCompleted }}</strong>
          <small>{{ t('downloads.statCompletedSub') }}</small>
        </div>
      </div>
      <div class="stat-card">
        <span class="stat-icon gray"><FileCheck :size="19" /></span>
        <div>
          <span class="stat-label">{{ t('downloads.statSkipped') }}</span>
          <strong>{{ sessionSkipped }}</strong>
          <small>{{ t('downloads.statSkippedSub') }}</small>
        </div>
      </div>
    </section>

    <!-- Banner FLOOD_WAIT con Temporizador -->
    <div v-if="floodWaitCountdown > 0" class="flood-alert-banner">
      <div class="flood-alert-icon"><Clock3 :size="22" /></div>
      <div class="flood-alert-body">
        <h3>{{ t('downloads.floodBannerTitle') }}</h3>
        <p>{{ t('downloads.floodBannerText') }}</p>
      </div>
      <div class="flood-alert-timer">
        <span>{{ t('downloads.floodCountdown') }}</span>
        <strong>{{ formatFloodWaitTime(floodWaitCountdown) }}</strong>
      </div>
    </div>

    <!-- Monitor de Actividad en Tiempo Real -->
    <div class="content-grid-single">
      <section class="panel activity-panel">
        <div class="panel-heading">
          <div>
            <span class="eyebrow">{{ t('downloads.monitorKicker') }}</span>
            <h2>{{ t('downloads.monitorTitle') }}</h2>
          </div>
          <div class="header-actions">
            <AppButton
              v-if="hasActiveOrQueued || allActivePaused"
              variant="secondary"
              size="sm"
              @click="allActivePaused ? emit('resume-all') : emit('pause-all')"
            >
              <component :is="allActivePaused ? Play : Pause" :size="12" />
              {{
                allActivePaused
                  ? t('downloads.resumeAll')
                  : t('downloads.pauseAll')
              }}
            </AppButton>
            <AppButton
              v-if="activeDownloads.length || pendingDownloads.length"
              variant="secondary"
              size="sm"
              tone="danger"
              @click="emit('cancel-all')"
            >
              <X :size="12" />
              <span>{{ t('downloads.cancelAll') }}</span>
            </AppButton>
            <div v-if="disk" class="disk-monitor">
              <div class="disk-bar">
                <div
                  class="fill"
                  :style="{
                    width: disk.percent + '%',
                    backgroundColor:
                      disk.status === 'red' ? '#ff4d4d' : '#4dff4d'
                  }"
                ></div>
              </div>
              <small>{{
                t('downloads.diskLabel', {
                  total: disk.total_str,
                  free: disk.projected_free_str
                })
              }}</small>
            </div>
            <AppPill>
              {{
                t('downloads.tasksPill', {
                  n: activeDownloads.length + pendingDownloads.length
                })
              }}
            </AppPill>
          </div>
        </div>

        <div
          v-if="!activeDownloads.length && !pendingDownloads.length"
          class="empty-state"
        >
          <Activity :size="28" />
          <p>{{ t('downloads.emptyTitle') }}</p>
          <small>{{ t('downloads.emptySub') }}</small>
        </div>

        <div
          v-for="item in monitorDownloads"
          :key="item.id"
          class="download-row"
          :class="{
            'is-dragging': draggedId === item.id,
            'is-drag-over': dragOverId === item.id
          }"
          @dragover="onQueueDragOver(item.id, $event)"
          @dragleave="onQueueDragLeave(item.id)"
          @drop="onQueueDrop(item.id)"
        >
          <div
            v-if="monitorDownloads.length > 1"
            class="queue-drag-handle"
            draggable="true"
            :title="t('downloads.reorderTip')"
            :aria-label="t('downloads.reorderTip')"
            @dragstart="onQueueDragStart(item.id, $event)"
            @dragend="onQueueDragEnd"
          >
            <Menu :size="14" />
          </div>
          <div class="file-symbol"><FileDown :size="16" /></div>
          <div class="file-info">
            <strong :title="item.file_name">{{ item.file_name }}</strong>
            <!-- El ETA solo se pinta mientras descarga de verdad: en pausa o en
                 cola la última estimación ya no vale para nada. -->
            <span
              >{{ item.current_str }} / {{ item.total_str }} · {{ item.speed
              }}<template v-if="item.status === 'downloading' && item.eta">
                · {{ t('downloads.etaPrefix') }}
                <b class="eta">{{ item.eta }}</b></template
              ></span
            >
            <div class="progress-track">
              <div
                class="progress-fill"
                :style="{ width: `${progress(item)}%` }"
              ></div>
            </div>
          </div>
          <div class="row-side">
            <div class="row-progress">
              <b>{{ progress(item).toFixed(0) }}%</b>
              <span
                v-if="
                  floodWaitCountdown > 0 &&
                  ['downloading', 'queued'].includes(item.status)
                "
                class="flood-status-pill"
              >
                FLOOD_WAIT ({{ floodWaitCountdown }}s)
              </span>
              <span v-else :title="item.error || undefined">{{
                statusText(item.status)
              }}</span>
            </div>
            <div class="row-actions">
              <AppButton
                v-if="
                  ['downloading', 'queued', 'pending'].includes(item.status)
                "
                variant="text"
                tone="warning"
                class="pause-action"
                @click="emit('pause-download', item.id)"
              >
                <Gauge :size="12" /> {{ t('downloads.pause') }}
              </AppButton>
              <AppButton
                v-if="item.status === 'paused'"
                variant="text"
                tone="success"
                class="resume-action"
                @click="emit('resume-download', item.id)"
              >
                <ArrowUpRight :size="12" /> {{ t('downloads.resume') }}
              </AppButton>
              <AppButton
                variant="text"
                class="cancel-action"
                @click="emit('cancel-download', item.id)"
              >
                <X :size="12" /> {{ t('downloads.cancel') }}
              </AppButton>
            </div>
          </div>
        </div>
      </section>
    </div>

    <!-- Historial Reciente -->
    <section class="panel recent-panel">
      <div class="panel-heading">
        <div>
          <span class="eyebrow">{{ t('downloads.historyKicker') }}</span>
          <h2>{{ t('downloads.historyTitle') }}</h2>
        </div>
        <div class="header-actions">
          <select
            v-model="historySort"
            class="pager-select"
            :title="t('downloads.sortLabel')"
            :aria-label="t('downloads.sortLabel')"
          >
            <option v-for="key in HISTORY_SORT_KEYS" :key="key" :value="key">
              {{ t('downloads.sort.' + key) }}
            </option>
          </select>
          <AppPill>
            {{ t('downloads.historyTotal', { n: historyDownloads.length }) }}
          </AppPill>
        </div>
      </div>
      <div v-if="!recentDownloads.length" class="empty-small">
        {{ t('downloads.historyEmpty') }}
      </div>
      <div v-for="item in recentDownloads" :key="item.id" class="recent-row">
        <span
          class="recent-icon"
          :class="[item.status, 'kind-' + fileKind(item)]"
        >
          <component :is="fileKindIcon(item)" :size="16" />
        </span>
        <strong :title="item.file_name">{{ item.file_name }}</strong>
        <span class="recent-ext">{{ fileExtension(item) }}</span>
        <span class="recent-size">{{ item.total_str }}</span>
        <span
          class="badge"
          :class="item.status"
          :title="item.error || undefined"
        >
          {{
            item.error && item.error.includes('FLOOD_WAIT')
              ? 'FLOOD_WAIT'
              : statusText(item.status)
          }}
        </span>
        <button
          v-if="['completed', 'skipped'].includes(item.status)"
          class="open-folder-button"
          type="button"
          :title="t('downloads.openFolder')"
          :aria-label="t('downloads.openFolder')"
          @click="emit('open-folder', item)"
        >
          <Folder :size="14" />
        </button>
        <button
          v-if="item.status === 'completed'"
          class="open-button"
          type="button"
          :title="t('downloads.openFile')"
          :aria-label="t('downloads.openFile')"
          @click="emit('open-file', item)"
        >
          <ExternalLink :size="14" />
        </button>
        <button
          v-if="['failed', 'cancelled'].includes(item.status)"
          class="retry-button"
          type="button"
          :title="t('downloads.retryDownload')"
          :aria-label="t('downloads.retryDownload')"
          @click="emit('retry-download', item)"
        >
          <RotateCcw :size="14" />
        </button>
        <button
          v-if="
            ['completed', 'failed', 'cancelled', 'skipped'].includes(
              item.status
            )
          "
          class="delete-button"
          type="button"
          :title="t('downloads.deleteEntry')"
          :aria-label="t('downloads.deleteEntry')"
          @click="emit('delete-download', item)"
        >
          <Trash2 :size="14" />
        </button>
      </div>

      <!-- Paginador del historial: el estado (`historyPage`/`pageSize`) sigue
           siendo de la vista; el componente solo lo edita vía v-model. -->
      <AppPagination
        v-if="historyDownloads.length"
        v-model:page="historyPage"
        v-model:size="pageSize"
        :total="historyDownloads.length"
        :sizes="PAGE_SIZES"
      />
    </section>
  </div>
</template>
