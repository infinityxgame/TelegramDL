<script setup>
import { computed } from 'vue'
import { AlertCircle, X } from '../icons'
import { useI18n } from '../i18n'

const props = defineProps({
  show: { type: Boolean, default: false },
  // GOOS del servidor: ffmpeg se ejecuta allí, no en el navegador.
  platform: { type: String, default: '' }
})

const emit = defineEmits(['close'])

const { t } = useI18n()

const PLATFORMS = [
  {
    id: 'windows',
    nameKey: 'downloads.ffmpeg.windows',
    commandKey: 'downloads.ffmpeg.windowsCommand'
  },
  {
    id: 'darwin',
    nameKey: 'downloads.ffmpeg.macos',
    commandKey: 'downloads.ffmpeg.macosCommand'
  },
  {
    id: 'linux',
    nameKey: 'downloads.ffmpeg.linux',
    commandKey: 'downloads.ffmpeg.linuxCommands',
    noteKey: 'downloads.ffmpeg.linuxNote'
  }
]

const detectedId = computed(() =>
  PLATFORMS.some((entry) => entry.id === props.platform) ? props.platform : ''
)

// La plataforma del servidor va primero para que sus instrucciones queden a
// la vista sin desplazarse.
const platforms = computed(() => {
  const list = PLATFORMS.map((entry) => ({ ...entry }))
  const index = list.findIndex((entry) => entry.id === detectedId.value)
  if (index > 0) {
    const [detected] = list.splice(index, 1)
    list.unshift(detected)
  }
  return list
})
</script>

<template>
  <Teleport to="body">
    <Transition name="fade">
      <div v-if="show" class="modal-overlay" @click.self="emit('close')">
        <div
          class="modal-content ffmpeg-modal"
          role="dialog"
          aria-modal="true"
          aria-labelledby="ffmpeg-help-title"
        >
          <div class="modal-header">
            <div class="header-icon">
              <AlertCircle :size="20" />
            </div>
            <h3 id="ffmpeg-help-title">{{ t('downloads.ffmpeg.title') }}</h3>
            <button
              type="button"
              class="close-btn"
              :aria-label="t('common.close')"
              @click="emit('close')"
            >
              <X :size="18" />
            </button>
          </div>
          <div class="modal-body">
            <p class="ffmpeg-intro">{{ t('downloads.ffmpeg.intro') }}</p>
            <section
              v-for="entry in platforms"
              :key="entry.id"
              class="ffmpeg-platform"
              :class="{ detected: entry.id === detectedId }"
            >
              <div class="ffmpeg-platform-head">
                <strong>{{ t(entry.nameKey) }}</strong>
                <span v-if="entry.id === detectedId">
                  {{ t('downloads.ffmpeg.serverPlatform') }}
                </span>
              </div>
              <p v-if="entry.noteKey" class="ffmpeg-note">
                {{ t(entry.noteKey) }}
              </p>
              <code class="ffmpeg-command">{{ t(entry.commandKey) }}</code>
            </section>
          </div>
          <div class="modal-footer">
            <button
              type="button"
              class="confirm-btn primary"
              @click="emit('close')"
            >
              {{ t('common.understood') }}
            </button>
          </div>
        </div>
      </div>
    </Transition>
  </Teleport>
</template>

<style scoped>
.modal-overlay {
  position: fixed;
  inset: 0;
  z-index: 10000;
  display: flex;
  align-items: center;
  justify-content: center;
  padding: 16px;
  background: rgba(2, 8, 19, 0.75);
  backdrop-filter: blur(8px);
}

.modal-content {
  width: min(500px, 100%);
  overflow: hidden;
  border: 1px solid var(--user-border-light);
  border-radius: 18px;
  background: var(--user-surface);
  box-shadow:
    0 25px 50px -12px rgba(0, 0, 0, 0.5),
    0 0 35px var(--user-glow);
}

.modal-header {
  position: relative;
  display: flex;
  align-items: center;
  gap: 12px;
  padding: 20px 24px;
  border-bottom: 1px solid var(--user-border);
}

.header-icon {
  display: grid;
  place-items: center;
  flex: none;
  width: 36px;
  height: 36px;
  border-radius: 10px;
  background: var(--user-icon-bg);
  color: var(--user-accent);
}

.modal-header h3 {
  margin: 0;
  color: var(--user-text);
  font:
    600 16px 'Space Grotesk',
    sans-serif;
}

.close-btn {
  display: grid;
  place-items: center;
  margin-left: auto;
  padding: 4px;
  border: 0;
  background: transparent;
  color: var(--user-text-dim);
  cursor: pointer;
}

.close-btn:hover {
  color: var(--user-accent);
}

.modal-body {
  display: flex;
  flex-direction: column;
  gap: 12px;
  max-height: min(58vh, 560px);
  overflow-y: auto;
  padding: 22px 24px;
  color: var(--user-text-dim);
  font-size: 13px;
  line-height: 1.55;
}

.ffmpeg-intro {
  margin: 0;
}

.ffmpeg-platform {
  padding: 11px 12px;
  border: 1px solid var(--user-border-light);
  border-radius: 10px;
  background: var(--user-bg-base);
}

.ffmpeg-platform.detected {
  border-color: var(--user-accent);
  box-shadow: 0 0 0 2px var(--user-glow);
}

.ffmpeg-platform-head {
  display: flex;
  align-items: center;
  justify-content: space-between;
  gap: 10px;
}

.ffmpeg-platform-head strong {
  color: var(--user-text);
  font-size: 13px;
}

.ffmpeg-platform-head span {
  flex: none;
  padding: 2px 7px;
  border: 1px solid var(--user-border-light);
  border-radius: 999px;
  color: var(--user-accent);
  font-size: 10px;
  font-weight: 600;
  letter-spacing: 0.02em;
  text-transform: uppercase;
}

.ffmpeg-note {
  margin: 7px 0 0;
  font-size: 12px;
}

.ffmpeg-command {
  display: block;
  margin-top: 8px;
  padding: 8px 10px;
  overflow-wrap: anywhere;
  border: 1px solid var(--user-border);
  border-radius: 7px;
  background: var(--user-surface-light);
  color: var(--user-text);
  font-family:
    ui-monospace, SFMono-Regular, Consolas, 'Liberation Mono', monospace;
  font-size: 12px;
  line-height: 1.55;
  white-space: pre-wrap;
}

.modal-footer {
  display: flex;
  justify-content: flex-end;
  gap: 12px;
  padding: 16px 24px;
  border-top: 1px solid var(--user-border);
  background: var(--user-bg-base);
}

button {
  padding: 10px 18px;
  border-radius: 10px;
  font-size: 13px;
  font-weight: 600;
  cursor: pointer;
  transition: all 0.2s;
}

.confirm-btn {
  border: 0;
}

.confirm-btn.primary {
  background: var(--user-gradient);
  color: var(--user-bg-base);
}

.confirm-btn.primary:hover {
  opacity: 0.9;
  box-shadow: 0 4px 15px var(--user-glow);
}

.fade-enter-active,
.fade-leave-active {
  transition: opacity 0.2s ease;
}

.fade-enter-from,
.fade-leave-to {
  opacity: 0;
}
</style>
