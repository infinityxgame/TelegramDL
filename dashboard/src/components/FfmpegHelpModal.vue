<script setup>
import { computed, onBeforeUnmount, ref } from 'vue'
import { AlertCircle, Check, Copy, X } from '../icons'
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

// La ayuda solo muestra el sistema donde se ejecuta el servidor: los comandos
// de otros sistemas no le sirven al usuario. Si el servidor no informa una
// plataforma reconocida, se muestran todas como respaldo.
const platforms = computed(() => {
  if (!detectedId.value) return PLATFORMS
  return PLATFORMS.filter((entry) => entry.id === detectedId.value)
})

const copiedId = ref('')
let copyResetTimer = null

const writeClipboard = async (text) => {
  try {
    await navigator.clipboard.writeText(text)
    return
  } catch (err) {
    // Navegadores sin permiso de portapapeles (o contexto no seguro).
    console.warn('Clipboard API unavailable, using fallback:', err)
  }
  const area = document.createElement('textarea')
  area.value = text
  area.style.position = 'fixed'
  area.style.opacity = '0'
  document.body.appendChild(area)
  area.select()
  try {
    if (!document.execCommand('copy')) {
      throw new Error('execCommand copy returned false')
    }
  } finally {
    document.body.removeChild(area)
  }
}

const copyCommand = async (entry) => {
  try {
    await writeClipboard(t(entry.commandKey))
    copiedId.value = entry.id
    if (copyResetTimer) clearTimeout(copyResetTimer)
    copyResetTimer = setTimeout(() => {
      copiedId.value = ''
      copyResetTimer = null
    }, 2000)
  } catch (err) {
    console.error('Error copying ffmpeg command:', err)
  }
}

onBeforeUnmount(() => {
  if (copyResetTimer) clearTimeout(copyResetTimer)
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
            >
              <div class="ffmpeg-platform-head">
                <strong>{{ t(entry.nameKey) }}</strong>
              </div>
              <p v-if="entry.noteKey" class="ffmpeg-note">
                {{ t(entry.noteKey) }}
              </p>
              <div class="ffmpeg-command-box">
                <code class="ffmpeg-command">{{ t(entry.commandKey) }}</code>
                <button
                  type="button"
                  class="ffmpeg-copy-btn"
                  :class="{ copied: copiedId === entry.id }"
                  :title="
                    copiedId === entry.id
                      ? t('downloads.ffmpeg.commandCopied')
                      : t('downloads.ffmpeg.copyCommand')
                  "
                  :aria-label="
                    copiedId === entry.id
                      ? t('downloads.ffmpeg.commandCopied')
                      : t('downloads.ffmpeg.copyCommand')
                  "
                  @click="copyCommand(entry)"
                >
                  <Check v-if="copiedId === entry.id" :size="14" />
                  <Copy v-else :size="14" />
                </button>
              </div>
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

.ffmpeg-platform-head {
  display: flex;
  align-items: center;
  gap: 10px;
}

.ffmpeg-platform-head strong {
  color: var(--user-text);
  font-size: 13px;
}

.ffmpeg-note {
  margin: 7px 0 0;
  font-size: 12px;
}

.ffmpeg-command-box {
  display: flex;
  align-items: flex-start;
  gap: 8px;
  margin-top: 8px;
  padding: 8px 8px 8px 10px;
  border: 1px solid var(--user-border);
  border-radius: 7px;
  background: var(--user-surface-light);
}

.ffmpeg-command {
  flex: 1;
  min-width: 0;
  margin: 0;
  overflow-wrap: anywhere;
  color: var(--user-text);
  font-family:
    ui-monospace, SFMono-Regular, Consolas, 'Liberation Mono', monospace;
  font-size: 12px;
  line-height: 1.55;
  white-space: pre-wrap;
}

.ffmpeg-copy-btn {
  display: grid;
  place-items: center;
  flex: none;
  width: 26px;
  height: 26px;
  padding: 0;
  border: 1px solid transparent;
  border-radius: 6px;
  background: transparent;
  color: var(--user-text-dim);
  line-height: 0;
  cursor: pointer;
  transition: all 0.2s;
}

.ffmpeg-copy-btn:hover {
  border-color: var(--user-border-light);
  background: var(--user-bg-base);
  color: var(--user-accent);
}

.ffmpeg-copy-btn:focus-visible {
  outline: 2px solid var(--user-accent);
  outline-offset: 1px;
}

.ffmpeg-copy-btn.copied {
  color: var(--user-accent);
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
