import { useMemo, useState } from 'react'
import type { Settings } from './useSettings'
import { previewSize, usePreviews, type PreviewResult } from './source'
import { newID, type Job } from './queue'

const resolutions = ['4320p', '2160p', '1440p', '1080p', '720p', '480p', '360p']

export function qualityOptions(quality: string, available?: string[]) {
  const sizes = new Set(available?.length ? available : resolutions)
  if (quality.endsWith('p')) sizes.add(quality)
  return ['best', ...[...sizes].sort((a, b) => parseInt(b) - parseInt(a)), 'worst']
}

export function createJob(
  url: string,
  settings: Settings,
  playlist: boolean,
  result?: PreviewResult,
): Job {
  const {
    audio,
    videoFormat,
    audioFormat,
    quality,
    folder,
    browser,
    bitrate,
    metadata,
    thumbnail,
    subtitles,
    recode,
  } = settings
  return {
    title: result?.preview?.title || new URL(url).hostname,
    size: !playlist && result?.preview && !result.refreshing
      ? previewSize(result.preview, settings)
      : undefined,
    state: 'waiting',
    request: {
      ID: newID(),
      URL: url,
      Folder: folder,
      Browser: browser,
      Audio: audio,
      Playlist: playlist,
      Format: audio ? audioFormat : videoFormat,
      Quality: quality,
      Bitrate: bitrate,
      Items: playlist ? (result?.selected?.join(',') ?? '') : '',
      Metadata: metadata,
      Thumbnail: thumbnail,
      Subtitles: audio ? '' : subtitles,
      Recode: !audio && recode,
    },
  }
}

export function useDownloadForm(settings: Settings, enqueue: (jobs: Job[]) => void) {
  const [source, setSource] = useState('')
  const [playlist, setPlaylist] = useState(false)
  const links = useMemo(() => [...new Set(source.trim().split(/\s+/).filter(Boolean))], [source])
  const urls = useMemo(
    () => links.filter((u) => /^https?:\/\//i.test(u) && URL.canParse(u)),
    [links],
  )
  const valid = urls.length > 0 && urls.length === links.length
  const { results, select } = usePreviews(urls, settings, playlist)
  const preview = urls.length === 1 ? results.get(urls[0])?.preview : undefined
  const qualities = qualityOptions(settings.quality, preview?.qualities)
  function disabledReason() {
    if (!links.length) return 'Вставьте ссылку'
    if (!valid) return 'Проверьте формат ссылок'
    if (!settings.folder) return 'Выберите папку для сохранения'
    if (playlist && urls.some((url) => !results.has(url))) return 'Дождитесь списка видео'
    if (playlist && urls.some((url) => results.get(url)?.selected?.length === 0))
      return 'Выберите хотя бы одно видео в каждом плейлисте'
    return ''
  }
  const reason = disabledReason()
  function submit() {
    if (reason) return
    enqueue(urls.map((url) => createJob(url, settings, playlist, results.get(url))))
    setSource('')
    setPlaylist(false)
  }
  return {
    sourceProps: { settings, source, setSource, valid, urls, results, playlist, setPlaylist },
    select,
    qualities,
    reason,
    submit,
  }
}
