import { ref } from 'vue'
import { t, useI18n } from '../i18n'

// Chequeo, aviso e instalacion de actualizaciones de la app. Se aisla del
// resto de App.vue porque su ciclo (poll de progreso, dialogo de confirmacion,
// posposicion y notas de version) es independiente del estado de descargas.
export function useUpdater({ api, showMessage, openConfirm }) {
  const { locale } = useI18n()
  const version = ref('')
  const updateInfo = ref(null)
  const releaseNotes = ref(null)
  const isUpdating = ref(false)
  const isUpdateForced = ref(false)
  const updatePostponedVersion = ref(null)
  const updateProgress = ref({
    status: 'idle',
    downloaded: 0,
    total: 0,
    percentage: 0
  })
  let promptedChangelogVersion = ''

  // El cuerpo del Release contiene las dos traducciones. Solo se extrae el
  // bloque del idioma activo; si falta, se usa el otro como respaldo.
  const localizedNotes = (body) => {
    const lines = String(body || '').split(/\r?\n/)
    const languages =
      locale.value === 'en' ? ['English', 'Español'] : ['Español', 'English']

    for (const language of languages) {
      const heading = '### ' + language
      const start = lines.findIndex(
        (line) => line.trim().toLowerCase() === heading.toLowerCase()
      )
      if (start < 0) continue

      let end = start + 1
      while (
        end < lines.length &&
        !/^###\s+/.test(lines[end]) &&
        !/^##\s+\[/.test(lines[end])
      ) {
        end++
      }

      return (
        lines
          .slice(start + 1, end)
          .join('\n')
          .trim()
          // El título de cada sección queda seguido inmediatamente por su contenido.
          .replace(/^####\s+(.+)\r?\n(?:[ \t]*\r?\n)?/gm, '$1\n')
          .replace(/^\s*\x60{3}[^\n]*\n/gm, '')
          .replace(/^\s*\x60{3}\s*$/gm, '')
          .replace(/^(\s*)-\s+/gm, '$1○ ')
          .replace(/\x60([^\x60]+)\x60/g, '$1')
          .replace(/\*\*([^*]+)\*\*/g, '$1')
          // Conserva una sola línea en blanco entre Novedades y Mejoras.
          .replace(/\n{3,}/g, '\n\n')
          .trim()
      )
    }
    return lines.join('\n').trim()
  }

  const showInstalledChangelogOnce = (data) => {
    const latestVersion = String(data.latest || '').replace(/^v/i, '')
    const currentVersion = String(data.current || '').replace(/^v/i, '')
    if (
      data.update_available ||
      !latestVersion ||
      latestVersion !== currentVersion ||
      !data.changelog ||
      promptedChangelogVersion === currentVersion
    ) {
      return
    }

    const storageKey = `tgdl_changelog_seen_${currentVersion}`
    try {
      if (localStorage.getItem(storageKey) === '1') return
      localStorage.setItem(storageKey, '1')
    } catch {
      // El control en memoria evita repetir el diálogo si el almacenamiento
      // local no está disponible durante esta sesión.
    }

    promptedChangelogVersion = currentVersion
    openConfirm({
      title: t('update.whatsNewTitle', { version: data.current }),
      message: localizedNotes(data.changelog),
      confirmText: t('common.understood'),
      cancelText: '',
      type: 'primary',
      action: () => {}
    })
  }

  const installUpdate = async () => {
    try {
      isUpdating.value = true
      isUpdateForced.value = true
      await api('/api/update/install', { method: 'POST' })

      const pollProgress = async () => {
        try {
          const res = await api('/api/update/progress')
          updateProgress.value = res
          if (res.status.startsWith('error')) {
            isUpdating.value = false
            showMessage(t('update.progressError', { status: res.status }), true)
            return
          }
          if (res.status !== 'finishing') {
            setTimeout(pollProgress, 500)
          }
        } catch {
          setTimeout(pollProgress, 1000)
        }
      }
      pollProgress()
    } catch (err) {
      isUpdating.value = false
      showMessage(t('update.installError', { message: err.message }), true)
    }
  }

  const checkForUpdates = async (force = false) => {
    try {
      const data = await api('/api/update/check')
      version.value = data.current

      if (data.changelog) {
        releaseNotes.value = {
          version: data.latest || data.current,
          body: data.changelog,
          text: localizedNotes(data.changelog)
        }
      }

      if (data.update_available) {
        updateInfo.value = data
        if (force) {
          isUpdateForced.value = true
        } else if (
          !isUpdateForced.value &&
          updatePostponedVersion.value !== data.latest
        ) {
          const notes = localizedNotes(data.changelog)
          openConfirm({
            title: t('update.availableTitle'),
            message:
              t('update.availableText', { version: data.latest }) +
              (notes ? `\n\n${t('update.releaseNotesHeading')}\n${notes}` : ''),
            confirmText: t('update.updateNow'),
            cancelText: t('update.postpone'),
            type: 'primary',
            action: () => {
              isUpdateForced.value = true
              installUpdate()
            },
            cancelAction: () => {
              updatePostponedVersion.value = data.latest
            }
          })
        }
      } else {
        showInstalledChangelogOnce(data)
      }
    } catch (err) {
      console.error(t('console.updateCheckError'), err)
    }
  }

  return {
    version,
    updateInfo,
    releaseNotes,
    isUpdating,
    isUpdateForced,
    updatePostponedVersion,
    updateProgress,
    installUpdate,
    checkForUpdates
  }
}
