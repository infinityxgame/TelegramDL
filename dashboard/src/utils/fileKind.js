import {
  CardArchive,
  CardAudio,
  CardDocument,
  CardExecutable,
  CardFile,
  CardImage,
  CardSticker,
  CardVideo
} from '../icons'

// Clasificación por extensión; los formatos menos comunes de cada categoría
// también entran para no caer en el icono genérico.
const KIND_EXTENSIONS = {
  video: [
    'mp4',
    'mkv',
    'mov',
    'avi',
    'webm',
    'm4v',
    'flv',
    'wmv',
    'mpg',
    'mpeg',
    'mpe',
    'mpv',
    'm2v',
    'ts',
    'm2ts',
    'mts',
    'ogv',
    'vob',
    '3gp',
    '3g2',
    'rm',
    'rmvb',
    'asf',
    'divx',
    'f4v',
    'hevc',
    'h264',
    'h265'
  ],
  audio: [
    'mp3',
    'm4a',
    'm4b',
    'wav',
    'flac',
    'ogg',
    'oga',
    'opus',
    'aac',
    'wma',
    'aiff',
    'aif',
    'alac',
    'ape',
    'mid',
    'midi',
    'amr',
    'ac3',
    'dts',
    'mka'
  ],
  image: [
    'jpg',
    'jpeg',
    'png',
    'webp',
    'gif',
    'bmp',
    'tif',
    'tiff',
    'svg',
    'heic',
    'heif',
    'avif',
    'ico',
    'jfif',
    'psd',
    'raw',
    'cr2',
    'cr3',
    'nef',
    'arw',
    'dng',
    'orf',
    'rw2'
  ],
  executable: [
    'exe',
    'msi',
    'com',
    'bat',
    'cmd',
    'scr',
    'dll',
    'sys',
    'appx',
    'msix',
    'msixbundle',
    'appxbundle',
    'apk',
    'ipa',
    'appimage',
    'deb',
    'rpm',
    'run',
    'lnk'
  ],
  document: [
    'txt',
    'pdf',
    'doc',
    'docx',
    'dot',
    'rtf',
    'odt',
    'ods',
    'xls',
    'xlsx',
    'xlsm',
    'ppt',
    'pptx',
    'pptm',
    'pps',
    'ppsx',
    'csv',
    'tsv',
    'md',
    'markdown',
    'epub',
    'mobi',
    'azw',
    'azw3',
    'djvu',
    'tex',
    'log',
    'ini',
    'cfg',
    'conf',
    'yaml',
    'yml',
    'json',
    'xml',
    'html',
    'htm',
    'css',
    'scss',
    'less',
    'js',
    'mjs',
    'ts',
    'jsx',
    'tsx',
    'vue',
    'go',
    'py',
    'java',
    'c',
    'cpp',
    'h',
    'hpp',
    'cs',
    'php',
    'rb',
    'rs',
    'sh',
    'sql'
  ],
  archive: [
    'zip',
    'rar',
    '7z',
    'tar',
    'gz',
    'bz2',
    'xz',
    'tgz',
    'tbz',
    'tbz2',
    'txz',
    'zst',
    'lz',
    'lzma',
    'lz4',
    'cab',
    'ace',
    'arj',
    'sit',
    'sitx',
    'iso',
    'jar',
    'war',
    'ear'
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

export const fileExt = (item) => {
  const name = String(item.file_name || '')
  const dot = name.lastIndexOf('.')
  if (dot === -1 || dot === name.length - 1) return ''
  return name.slice(dot + 1).toLowerCase()
}

export const fileKind = (item) => {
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

export const fileKindIcon = (item) => KIND_ICONS[fileKind(item)] || CardFile

export const fileExtension = (item) => {
  const name = String(item.file_name || '')
  const ext = name.includes('.') ? name.split('.').pop() : ''
  return ext ? ext.toUpperCase() : 'FILE'
}
