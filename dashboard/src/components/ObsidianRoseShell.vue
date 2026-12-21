<script setup>
import { computed, ref } from 'vue'
import {
  ArrowDownToLine,
  Radio,
  Search,
  ScrollText,
  Settings2,
  Bell,
  Bot,
  Power,
  LogOut,
  UserCheck,
  Activity,
  Clock3,
  Gauge,
  X
} from '../icons'
import { useI18n } from '../i18n'

const { t } = useI18n()

const props = defineProps({
  activeView: { type: String, default: 'downloads' },
  viewTitle: { type: String, default: '' },
  totalSpeed: { type: String, default: '0 B/s' },
  floodWaitCountdown: { type: Number, default: 0 },
  websocketConnected: { type: Boolean, default: false },
  settings: { type: Object, required: true },
  downloads: { type: Array, default: () => [] },
  user: { type: Object, default: null },
  speedText: { type: String, default: '' },
  shutdownCountdown: { type: Number, default: 0 },
  message: { type: String, default: '' },
  error: { type: String, default: '' }
})

const emit = defineEmits([
  'navigate',
  'toggle-setting',
  'shutdown-toggle',
  'logout'
])

const inspectorOpen = ref(true)
const quickControlsOpen = ref(false)

const navigation = computed(() => [
  { id: 'downloads', label: t('nav.downloads'), icon: ArrowDownToLine },
  { id: 'listener', label: t('nav.listener'), icon: Radio },
  { id: 'scanner', label: t('nav.scanner'), icon: Search },
  { id: 'logs', label: t('nav.logs'), icon: ScrollText },
  { id: 'settings', label: t('nav.settings'), icon: Settings2 }
])

const activeDownloads = computed(() =>
  props.downloads.filter((item) =>
    ['downloading', 'queued', 'paused', 'pending'].includes(
      String(item.status || '').toLowerCase()
    )
  )
)

const progressOf = (item) => {
  const raw = Number(item.progress_percent ?? item.progress ?? item.percentage ?? 0)
  return Math.max(0, Math.min(100, raw))
}

const statusLabel = (item) => {
  const status = String(item.status || '').toLowerCase()
  if (status === 'downloading') return t('obsidian.downloading')
  if (status === 'paused') return t('obsidian.paused')
  if (status === 'queued' || status === 'pending') return t('obsidian.queued')
  return status
}

const openView = (view) => {
  quickControlsOpen.value = false
  emit('navigate', view)
}
</script>

<template>
  <div class="obsidian-workspace">
    <header class="obsidian-commandbar">
      <div class="obsidian-brand">
        <span class="obsidian-brand-mark">TG</span>
        <div class="obsidian-brand-copy">
          <strong>TelegramDL</strong>
          <span>OBSIDIAN ROSE</span>
        </div>
      </div>

      <nav class="obsidian-navigation" :aria-label="t('sidebar.controlPanel')">
        <button
          v-for="item in navigation"
          :key="item.id"
          type="button"
          :class="{ active: activeView === item.id }"
          :aria-current="activeView === item.id ? 'page' : undefined"
          @click="openView(item.id)"
        >
          <component :is="item.icon" :size="16" />
          <span>{{ item.label }}</span>
        </button>
      </nav>

      <div class="obsidian-command-meta">
        <span
          class="obsidian-connection"
          :class="{ offline: !websocketConnected }"
          :title="websocketConnected ? t('sidebar.serviceConnected') : t('sidebar.serviceDisconnected')"
        >
          <i></i>
          <span>{{ websocketConnected ? t('sidebar.serviceConnected') : t('sidebar.serviceDisconnected') }}</span>
        </span>
        <span class="obsidian-speed"><Activity :size="14" /> {{ totalSpeed }}</span>
        <button
          type="button"
          class="obsidian-icon-button"
          :aria-expanded="quickControlsOpen"
           :title="t('obsidian.quickControls')"
          @click="quickControlsOpen = !quickControlsOpen"
        >
          <Settings2 :size="17" />
          <span class="obsidian-chevron">⌄</span>
        </button>
      </div>

      <div v-if="quickControlsOpen" class="obsidian-quick-popover">
        <div class="obsidian-popover-heading">
          <strong>{{ t('obsidian.quickControls') }}</strong>
          <button type="button" @click="quickControlsOpen = false"  :aria-label="t('obsidian.close')">
            <X :size="15" />
          </button>
        </div>
        <button
          type="button"
          :class="{ enabled: settings.sound_notification }"
          @click="emit('toggle-setting', 'sound_notification')"
        >
          <Bell :size="15" />
          <span>{{ t('sidebar.soundLabel') }}</span>
          <b>{{ settings.sound_notification ? t('sidebar.stateOn') : t('sidebar.stateOff') }}</b>
        </button>
        <button
          type="button"
          :class="{ enabled: settings.bot_notifications }"
          @click="emit('toggle-setting', 'bot_notifications')"
        >
          <Bot :size="15" />
          <span>{{ t('sidebar.botLabel') }}</span>
          <b>{{ settings.bot_notifications ? t('sidebar.stateOn') : t('sidebar.stateOff') }}</b>
        </button>
        <button
          type="button"
          :class="{ enabled: settings.close_when_done }"
          @click="emit('toggle-setting', 'close_when_done')"
        >
          <LogOut :size="15" />
          <span>{{ t('sidebar.closeLabel') }}</span>
          <b>{{ settings.close_when_done ? t('sidebar.stateOn') : t('sidebar.stateOff') }}</b>
        </button>
        <button
          type="button"
          :class="{ enabled: settings.minimize_to_tray }"
          @click="emit('toggle-setting', 'minimize_to_tray')"
        >
          <Activity :size="15" />
          <span>{{ t('obsidian.systemTray') }}</span>
          <b>{{ settings.minimize_to_tray ? t('sidebar.stateOn') : t('sidebar.stateOff') }}</b>
        </button>
        <div class="obsidian-shutdown-row">
          <span><Power :size="15" /> {{ t('sidebar.shutdownLabel') }}</span>
          <label class="obsidian-switch">
            <input
              type="checkbox"
              :checked="settings.shutdown_when_done"
              @change="emit('shutdown-toggle', $event)"
            />
            <i></i>
          </label>
        </div>
        <small v-if="shutdownCountdown > 0">
          {{ t('sidebar.shutdownCountdown', { n: shutdownCountdown }) }}
        </small>
      </div>
    </header>

    <div v-if="floodWaitCountdown > 0" class="obsidian-flood-banner">
      <Clock3 :size="14" /> FLOOD_WAIT · {{ floodWaitCountdown }}s
    </div>

    <div class="obsidian-workbench" :class="{ 'inspector-closed': !inspectorOpen }">
      <main class="obsidian-stage">
        <div class="obsidian-stage-heading">
          <div>
            <span class="obsidian-overline">{{ t('obsidian.workspace') }} / {{ activeView.toUpperCase() }}</span>
            <h1>{{ viewTitle }}</h1>
          </div>
          <button
            type="button"
            class="obsidian-inspector-toggle"
            @click="inspectorOpen = !inspectorOpen"
          >
            <Settings2 :size="16" />
            <span>{{ inspectorOpen ? t('obsidian.hideInspector') : t('obsidian.showQueue') }}</span>
          </button>
        </div>

        <div v-if="message" class="obsidian-toast success">{{ message }}</div>
        <div v-if="error" class="obsidian-toast error">{{ error }}</div>

        <section class="obsidian-view-host">
          <slot />
        </section>
      </main>

      <aside v-if="inspectorOpen" class="obsidian-inspector">
        <div class="obsidian-inspector-head">
          <div>
            <span class="obsidian-overline">{{ t('obsidian.liveInspector') }}</span>
            <h2>{{ t('obsidian.downloadQueue') }}</h2>
          </div>
          <span class="obsidian-queue-count">{{ activeDownloads.length }}</span>
        </div>

        <div class="obsidian-inspector-stats">
          <div>
            <span>{{ t('obsidian.activeLimit') }}</span>
            <strong>{{ settings.max_concurrent_downloads }}</strong>
          </div>
          <div>
            <span>{{ t('obsidian.transferRate') }}</span>
            <strong>{{ totalSpeed }}</strong>
          </div>
        </div>

        <div v-if="!activeDownloads.length" class="obsidian-queue-empty">
          <div class="obsidian-empty-glyph"><Activity :size="22" /></div>
          <strong>{{ t('obsidian.queueClear') }}</strong>
          <span>{{ t('obsidian.queueHint') }}</span>
        </div>

        <button
          v-for="item in activeDownloads.slice(0, 8)"
          :key="item.id"
          type="button"
          class="obsidian-queue-item"
          @click="openView('downloads')"
        >
          <span class="obsidian-queue-item-top">
            <strong :title="item.file_name">{{ item.file_name || t('obsidian.telegramMedia') }}</strong>
            <small>{{ progressOf(item) }}%</small>
          </span>
          <span class="obsidian-progress-track">
            <i :style="{ width: progressOf(item) + '%' }"></i>
          </span>
          <span class="obsidian-queue-item-bottom">
            <span>{{ statusLabel(item) }}</span>
            <span>{{ item.speed || item.speed_str || '' }}</span>
          </span>
        </button>

        <button
          v-if="activeDownloads.length > 8"
          type="button"
          class="obsidian-more-queue"
          @click="openView('downloads')"
        >
          {{ t('obsidian.viewAllQueue', { n: activeDownloads.length }) }}
        </button>

        <div class="obsidian-inspector-foot">
          <div class="obsidian-user">
            <span class="obsidian-user-avatar"><UserCheck :size="15" /></span>
            <span>
              <strong>{{ user?.first_name || t('obsidian.telegramAccount') }}</strong>
              <small>{{ speedText }}</small>
            </span>
          </div>
          <button type="button" class="obsidian-logout" :title="t('sidebar.logoutTip')" @click="emit('logout')">
            <LogOut :size="16" />
          </button>
        </div>
      </aside>
    </div>

    <footer class="obsidian-statusbar">
      <span><i :class="{ offline: !websocketConnected }"></i>{{ websocketConnected ? t('sidebar.serviceConnected') : t('sidebar.serviceDisconnected') }}</span>
      <span><Gauge :size="13" /> {{ t('sidebar.currentLimit') }}: {{ settings.max_concurrent_downloads }}</span>
      <span><Activity :size="13" /> {{ speedText }}</span>
      <span class="obsidian-status-spacer"></span>
      <span class="obsidian-tray-state">
        {{ settings.minimize_to_tray ? t('obsidian.trayEnabled') : t('obsidian.trayDisabled') }}
      </span>
    </footer>
  </div>
</template>
