import { useEffect, useState, useRef } from 'react'
import { Link2, Clipboard, X, LoaderCircle, AlertCircle } from 'lucide-react'
import { siYoutube, siVk, siInstagram, siTiktok } from 'simple-icons'
import { ClipboardGetText } from '../wailsjs/runtime/runtime'
import { Cancel, Inspect } from '../wailsjs/go/desktop/App'
import type { desktop } from '../wailsjs/go/models'
import { Toggle } from './controls'
import { fileSize, newID } from './queue'
import type { Settings } from './useSettings'

function duration(seconds: number) {
  const parts = [
    Math.floor(seconds / 3600),
    Math.floor(seconds / 60) % 60,
    Math.floor(seconds % 60),
  ]
  return parts
    .slice(parts[0] ? 0 : 1)
    .map((n) => String(n).padStart(2, '0'))
    .join(':')
}

const previewLimit = 3

export type PreviewResult = {
  selected?: number[]
  preview?: desktop.Preview
  warning?: string
  refreshing?: boolean
}

export function usePreviews(urls: string[], settings: Settings, playlist: boolean) {
  const { browser, audio } = settings
  const format = playlist ? '' : audio ? 'audio' : settings.videoFormat
  const quality = playlist || audio ? '' : settings.quality
  const [results, setResults] = useState(new Map<string, PreviewResult>())
  const active = useRef(new Map<string, string>())

  useEffect(() => {
    setResults(new Map())
  }, [browser, playlist])

  useEffect(() => {
    const requests = active.current
    setResults((prev) => new Map([...prev].map(([url, item]) => [url, { ...item, refreshing: true }])))
    return () => {
      for (const id of requests.values()) void Cancel(id)
      requests.clear()
    }
  }, [browser, playlist, format, quality])

  useEffect(() => {
    const requests = active.current
    const wanted = new Set(urls)
    for (const [url, id] of requests) {
      if (!wanted.has(url)) {
        requests.delete(url)
        void Cancel(id)
      }
    }
    setResults((prev) => {
      const kept = new Map([...prev].filter(([url]) => wanted.has(url)))
      return kept.size === prev.size ? prev : kept
    })
  }, [urls])

  useEffect(() => {
    const requests = active.current
    const pending = urls.filter(
      (url) => (!results.has(url) || results.get(url)?.refreshing) && !requests.has(url),
    )
    if (!pending.length || requests.size >= previewLimit) return
    const timer = setTimeout(() => {
      for (const url of pending.slice(0, previewLimit - requests.size)) {
        const id = newID()
        requests.set(url, id)
        function finish(result: PreviewResult) {
          if (requests.get(url) !== id) return
          requests.delete(url)
          setResults((prev) => new Map(prev).set(url, result))
        }
        Inspect(id, url, browser, playlist, format, quality).then(
          (preview) => finish({ preview }),
          (error) => finish({ warning: String(error) }),
        )
      }
    }, 500)
    return () => clearTimeout(timer)
  }, [urls, results, browser, playlist, format, quality])

  function select(url: string, selected?: number[]) {
    setResults((prev) => new Map(prev).set(url, { ...prev.get(url), selected }))
  }
  return { results, select }
}

type Props = {
  settings: Settings
  source: string
  setSource: (source: string) => void
  valid: boolean
  urls: string[]
  results: Map<string, PreviewResult>
  notify: (text: string) => void
  playlist: boolean
  setPlaylist: (value: boolean) => void
}

export function Source({
  settings,
  source,
  setSource,
  valid,
  urls,
  results,
  notify,
  playlist,
  setPlaylist,
}: Props) {
  const field = useRef<HTMLTextAreaElement>(null)
  const pasteLabel = source.trim() ? 'Добавить из буфера обмена' : 'Вставить из буфера обмена'
  function change(text: string) {
    setSource(text)
    field.current?.focus()
  }
  async function paste() {
    try {
      const text = (await ClipboardGetText()).trim()
      if (!text) {
        notify('Буфер обмена пуст. Скопируйте ссылку на видео.')
        return
      }
      change([source.trim(), text].filter(Boolean).join('\n'))
    } catch {
      notify('Буфер обмена недоступен. Вставьте ссылку вручную.')
    }
  }
  return (
    <>
      <div className="source">
        <div className="source-input">
          <Link2 size={20} />
          <textarea
            ref={field}
            autoFocus
            rows={source ? 2 : 1}
            aria-label="Ссылки на видео или плейлист"
            placeholder="Вставьте одну или несколько ссылок"
            value={source}
            spellCheck={false}
            aria-invalid={!!source.trim() && !valid}
            onChange={(e) => setSource(e.target.value)}
          />
          {source && (
            <button className="icon" title="Очистить поле" onClick={() => change('')}>
              <X size={17} />
            </button>
          )}
        </div>
        <div className="source-tools">
          {!source.trim() ? (
            <div className="sites">
              {[siYoutube, siVk, siInstagram, siTiktok].map((site) => (
                <svg
                  key={site.slug}
                  role="img"
                  aria-label={site.title}
                  width="18"
                  height="18"
                  viewBox="0 0 24 24"
                  fill="currentColor"
                >
                  <title>{site.title}</title>
                  <path d={site.path} />
                </svg>
              ))}
            </div>
          ) : (
            <span className="hint" role="status">
              {!valid ? (
                'Нужна полная ссылка с http:// или https://'
              ) : urls.length === 1 && !results.has(urls[0]) ? (
                <>
                  <LoaderCircle className="spin" size={16} />
                  {playlist ? 'Получаем список видео…' : 'Проверяем ссылку…'}
                </>
              ) : urls.length > 1 ? (
                'Ссылок: ' + urls.length
              ) : (
                new URL(urls[0]).hostname
              )}
            </span>
          )}
          <Toggle label="Плейлист" value={playlist} change={setPlaylist} />
          <button className="paste" title={pasteLabel} aria-label={pasteLabel} onClick={paste}>
            <Clipboard size={17} />
          </button>
        </div>
      </div>
      <div className="previews">
        {urls.map((url) => (
          <Preview
            key={url}
            url={url}
            result={results.get(url)}
            settings={settings}
            multiple={!valid || urls.length > 1}
            playlist={playlist}
          />
        ))}
      </div>
    </>
  )
}

export function previewSize(preview: desktop.Preview, settings: Settings) {
  if (settings.audio && settings.audioFormat !== 'original') {
    if (['flac', 'wav'].includes(settings.audioFormat)) return
    return fileSize(preview.duration * parseInt(settings.bitrate) * 1000 / 8, true)
  }
  return fileSize(preview.bytes, preview.estimated || (!settings.audio && settings.recode))
}

function Preview({
  settings,
  url,
  result,
  multiple,
  playlist,
}: {
  settings: Settings
  url: string
  result?: PreviewResult
  multiple: boolean
  playlist: boolean
}) {
  if (!result)
    return multiple ? (
      <article className="preview">
        <LoaderCircle className="spin" size={16} />
        <div>
          <strong title={url}>{url}</strong>
        </div>
      </article>
    ) : null
  const { preview, warning } = result
  if (!preview)
    return (
      <div className="warning" role="alert">
        <AlertCircle size={18} />
        <div>
          {multiple && <strong title={url}>{url}</strong>}
          {playlist
            ? 'Список недоступен. Будет загружен весь плейлист.'
            : 'Предпросмотр недоступен. Можно попробовать скачать напрямую.'}
          <details>
            <summary>Показать причину</summary>
            {warning}
          </details>
        </div>
      </div>
    )
  const size = result.refreshing ? 'Уточняем размер…' : previewSize(preview, settings)
  return (
    <article className="preview">
      {/^https?:/.test(preview.thumbnail) && (
        <img src={preview.thumbnail} alt="" onError={(e) => (e.currentTarget.hidden = true)} />
      )}
      <div>
        <strong title={preview.title}>{preview.title}</strong>
        <small className="facts">
          {preview.uploader && <span>{preview.uploader}</span>}
          {preview.duration > 0 && <span>{duration(preview.duration)}</span>}
          {!preview.entries?.length && <span>{size ?? 'Размер неизвестен'}</span>}
        </small>
      </div>
    </article>
  )
}
