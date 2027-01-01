import { useEffect, useRef, useState } from 'react'
import { Cancel, Discard, Download, Inspect } from '../wailsjs/go/desktop/App'
import type { desktop } from '../wailsjs/go/models'
import { EventsOn } from '../wailsjs/runtime/runtime'

import { useLocalStorage } from './useLocalStorage'

type Status = 'waiting' | 'running' | 'paused' | 'failed' | 'done' | 'cancelled'
export type Job = {
  request: desktop.Request
  title: string
  currentTitle?: string
  state: Status
  percent?: number
  size?: string
  detail?: string
  metrics?: string[]
  folder?: string
}
type Progress = {
  title?: string
  filepath?: string
  playlist_index?: number
  playlist_count?: number
  filesize?: number
  filesize_approx?: number
  format_id?: string
  total_bytes?: number
  total_bytes_estimate?: number
  _percent_str?: string
  _speed_str?: string
  _eta_str?: string
}
type RecordItem = { title: string; folder: string; format: string; date: number; bytes?: number }
export const newID = () => crypto.getRandomValues(new Uint32Array(4)).join('-')
function readHistory(value: unknown): RecordItem[] {
  if (!Array.isArray(value)) return []
  return value
    .filter(
      (x) =>
        typeof x?.title === 'string' &&
        typeof x.folder === 'string' &&
        typeof x.format === 'string' &&
        typeof x.date === 'number' &&
        Number.isFinite(new Date(x.date).getTime()),
    )
    .slice(0, 200)
}

export function fileSize(bytes?: number, estimate = false) {
  if (!bytes || !Number.isFinite(bytes) || bytes < 1) return
  const units = ['Б', 'КБ', 'МБ', 'ГБ', 'ТБ']
  const index = Math.min(Math.floor(Math.log10(bytes) / 3), units.length - 1)
  const value = (bytes / 1000 ** index).toLocaleString('ru', { maximumFractionDigits: 2 })
  return (estimate ? '≈ ' : '') + value + ' ' + units[index]
}

function formatSpeed(speed?: string) {
  return speed?.trim().replace('MiB/s', 'МиБ/с').replace('KiB/s', 'КиБ/с')
}

function parseProgress(event: Progress): Partial<Job> | undefined {
  if (event.title && !event.filepath) {
    const { playlist_index: index, playlist_count: count } = event
    const detail = index ? 'Видео ' + index + (count ? ' из ' + count : '') : ''
    return { currentTitle: event.title, detail, metrics: [], percent: undefined }
  }
  if (!event._percent_str) return
  const percent = parseFloat(event._percent_str)
  const eta = event._eta_str?.trim()
  const metrics = [
    event._percent_str.trim(),
    formatSpeed(event._speed_str),
    eta && 'осталось ' + eta,
  ].filter((x): x is string => !!x && !x.includes('Unknown') && !x.includes('NA'))
  return {
    percent: Number.isFinite(percent) ? percent : undefined,
    metrics: percent === 100 ? ['Обработка…'] : metrics,
  }
}

function createHistoryEntry(job: Job, result: desktop.Result): RecordItem {
  return {
    title: job.title,
    folder: result.Folder,
    format: job.request.Format,
    date: Date.now(),
    bytes: result.Bytes,
  }
}

export function useQueue(limit: number) {
  const [jobs, setJobs] = useState<Job[]>([])
  const [history, setHistory] = useLocalStorage('history', [], readHistory)
  const active = useRef(new Map<string, Status>())
  function update(id: string, patch: Partial<Job>) {
    setJobs((list) => list.map((job) => (job.request.ID === id ? { ...job, ...patch } : job)))
  }
  async function run(job: Job) {
    const { request } = job,
      id = request.ID
    active.current.set(id, 'running')
    update(id, {
      state: 'running',
      currentTitle: undefined,
      percent: undefined,
      metrics: [],
      detail: 'Подготовка…',
    })
    let title = job.title
    let combined = false
    let probe: string | undefined
    const off = EventsOn('progress:' + id, (event: Progress) => {
      const progress = parseProgress(event)
      if (!progress) return
      if (progress.currentTitle) {
        if (!request.Playlist) title = progress.currentTitle
        combined = !!event.format_id?.includes('+')
        const preview = request.Playlist ? undefined : job.size
        progress.size = preview ?? fileSize(event.filesize) ?? fileSize(event.filesize_approx, true)
        // A split download reports the size of one track at a time.
        if (combined && !progress.size && !request.Playlist && !probe) {
          probe = newID()
          Inspect(probe, request.URL, request.Browser, false, request.Format, request.Quality)
            .catch(() => undefined)
            .then((info) => {
              const size = fileSize(info?.bytes, true)
              if (probe && size) update(id, { size })
              probe = undefined
            })
        }
      } else if (!combined && !(request.Audio && job.size)) {
        const size = fileSize(event.total_bytes) ?? fileSize(event.total_bytes_estimate, true)
        if (size) progress.size = size
      }
      update(id, progress)
    })
    try {
      const result = await Download(request)
      update(id, {
        title,
        state: 'done',
        folder: result.Folder,
        size: fileSize(result.Bytes),
        detail: 'Сохранено файлов: ' + result.Count,
      })
      const entry = createHistoryEntry({ ...job, title }, result)
      setHistory((old) => [entry, ...old].slice(0, 200))
    } catch (error) {
      const action = active.current.get(id)
      const state = action === 'cancelled' || action === 'paused' ? action : 'failed'
      if (state === 'cancelled') void Discard(id)
      update(id, { state, detail: state === 'failed' ? String(error) : undefined })
    } finally {
      off()
      if (probe) {
        void Cancel(probe)
        probe = undefined
      }
      active.current.delete(id)
    }
  }
  useEffect(() => {
    for (const job of jobs) {
      if (active.current.size >= limit) break
      if (job.state === 'waiting' && !active.current.has(job.request.ID)) void run(job)
    }
  }, [jobs, limit])
  function stop(id: string, state: 'cancelled' | 'paused') {
    if (!active.current.has(id)) {
      void Discard(id)
      update(id, { state })
      return
    }
    active.current.set(id, state)
    void Cancel(id)
  }
  return {
    jobs,
    history,
    clearHistory: () => setHistory([]),
    stop,
    retry: (id: string) => update(id, { state: 'waiting', detail: undefined }),
    remove: (id: string) => {
      void Discard(id)
      setJobs((list) => list.filter((j) => j.request.ID !== id))
    },
    add: (items: Job[]) => setJobs((list) => [...list, ...items]),
  }
}
