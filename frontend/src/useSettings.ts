import { useEffect } from 'react'
import type { desktop } from '../wailsjs/go/models'
import { ChooseFolder } from '../wailsjs/go/desktop/App'
import { useLocalStorage } from './useLocalStorage'

export const browsers = ['', 'chrome', 'firefox', 'safari', 'edge']
export const themes = ['system', 'light', 'dark']
export const bitrates = ['96k', '128k', '160k', '192k', '256k', '320k']
export const limits = ['1', '2', '3', '4']

export function readSettings(defaults: desktop.Defaults, value: unknown) {
  const saved = value && typeof value === 'object' ? (value as Record<string, unknown>) : {}
  const text = (key: string) => (typeof saved[key] === 'string' ? saved[key] : '')
  const option = (key: string, options: string[], fallback: string) =>
    options.includes(text(key)) ? text(key) : fallback
  // Earlier versions persisted both defaults even if the user never touched them.
  const oldDefaults = !saved.version && saved.metadata === false && saved.thumbnail === false
  return {
    version: 2,
    audio: saved.audio === true,
    videoFormat: option('videoFormat', defaults.VideoFormats, defaults.VideoFormat),
    audioFormat: option('audioFormat', defaults.AudioFormats, defaults.AudioFormat),
    quality: /^(best|worst|[1-9]\d*p)$/.test(text('quality')) ? text('quality') : defaults.Quality,
    bitrate: option('bitrate', bitrates, defaults.Bitrate),
    folder: text('folder') || defaults.Folder,
    browser: option('browser', browsers, ''),
    metadata: oldDefaults || saved.metadata !== false,
    thumbnail: oldDefaults || saved.thumbnail !== false,
    subtitles: text('subtitles'),
    recode: saved.recode === true,
    theme: option('theme', themes, 'system'),
    limit:
      typeof saved.limit === 'number' && limits.includes(String(saved.limit)) ? saved.limit : 2,
  }
}
export type Settings = ReturnType<typeof readSettings>
export type Preferences = ReturnType<typeof useSettings>

export function useSettings(defaults: desktop.Defaults, notify: (message: string) => void) {
  const [settings, setSettings] = useLocalStorage(
    'settings',
    readSettings(defaults, null),
    (value) => readSettings(defaults, value),
  )
  function patch(values: Partial<Settings>) {
    setSettings((old) => ({ ...old, ...values }))
  }
  async function choose() {
    try {
      const folder = await ChooseFolder(settings.folder)
      if (folder) patch({ folder })
    } catch (error) {
      notify(String(error))
    }
  }
  useEffect(() => {
    document.documentElement.dataset.theme = settings.theme
  }, [settings.theme])
  return { settings, patch, choose }
}
