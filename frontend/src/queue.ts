import { useEffect, useRef, useState } from 'react'
import { Cancel, Discard, Download } from '../wailsjs/go/desktop/App'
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
  detail?: string
  metrics?: string[]
  folder?: string
}
type Progress = {
  title?: string
  filepath?: string
  playlist_index?: number
  playlist_count?: number
  _percent_str?: string
  _speed_str?: string
  _eta_str?: string
}
type RecordItem = { title: string; folder: string; format: string; date: number }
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
  return { title: job.title, folder: result.Folder, format: job.request.Format, date: Date.now() }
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
    const off = EventsOn('progress:' + id, (event: Progress) => {
      const progress = parseProgress(event)
      if (!progress) return
      if (!request.Playlist && progress.currentTitle) title = progress.currentTitle
      update(id, progress)
    })
    try {
      const result = await Download(request)
      update(id, {
        title,
        state: 'done',
        folder: result.Folder,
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
