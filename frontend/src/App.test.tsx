/// <reference types="vitest/jsdom" />
// @vitest-environment jsdom
import { act, cleanup, fireEvent, render, renderHook, screen } from '@testing-library/react'
import { afterEach, expect, test, vi } from 'vitest'
import { desktop } from '../wailsjs/go/models'
import { App } from './App'
import { useQueue } from './queue'
import { createJob, qualityOptions } from './useDownloadForm'
import { readSettings } from './useSettings'
import { Cancel, Download, Inspect } from '../wailsjs/go/desktop/App'
import { EventsOn } from '../wailsjs/runtime/runtime'

vi.mock('../wailsjs/go/desktop/App', () => ({
  Inspect: vi.fn(),
  Download: vi.fn(),
  Cancel: vi.fn(),
  Discard: vi.fn(),
}))
vi.mock('../wailsjs/runtime/runtime', () => ({ EventsOn: vi.fn(() => () => {}) }))

// Node 26 reserves global localStorage even when its storage file is disabled.
vi.stubGlobal('localStorage', jsdom.window.localStorage)

const defaults = {
  VideoFormats: ['mp4', 'webm'],
  AudioFormats: ['mp3', 'flac'],
  BitrateFormats: ['mp3'],
  Folder: '/downloads',
  VideoFormat: 'webm',
  AudioFormat: 'flac',
  Quality: '720p',
  Bitrate: '160k',
  Missing: [],
}
const settings = readSettings(defaults, null)
const first = 'https://example.org/first'
const second = 'https://example.org/second'
const complete = { Folder: defaults.Folder, Count: 1, Bytes: 1250000000 }
afterEach(() => {
  cleanup()
  vi.useRealTimers()
  vi.restoreAllMocks()
  vi.clearAllMocks()
  window.localStorage.clear()
})

test('keeps separate playlist selections across edits and navigation', async () => {
  vi.useFakeTimers()
  vi.mocked(Inspect).mockImplementation(
    async (_, url) =>
      new desktop.Preview({
        title: url,
        uploader: '',
        duration: 0,
        thumbnail: '',
        qualities: ['1080p', '480p'],
        entries: [1, 2].map((i) => ({ playlist_index: i, title: url + ' #' + i, duration: 0 })),
      }),
  )
  vi.mocked(Download).mockResolvedValue(complete)
  render(<App defaults={defaults} />)
  const input = () => screen.getByLabelText('Ссылки на видео или плейлист')
  const change = async (value: string) => {
    fireEvent.change(input(), { target: { value } })
    await act(() => vi.advanceTimersByTimeAsync(550))
  }
  fireEvent.click(screen.getByLabelText('Плейлист'))
  await change(first)
  expect((screen.getByLabelText('Качество') as HTMLSelectElement).value).toBe('720p')
  fireEvent.click(screen.getByLabelText('2. ' + first + ' #2'))
  await change(second + '\n' + first)
  fireEvent.click(screen.getByLabelText('1. ' + second + ' #1'))
  fireEvent.click(screen.getByText('История'))
  fireEvent.click(screen.getByText('Новая загрузка'))
  expect(Inspect).toHaveBeenCalledTimes(2)
  const last = screen.getByLabelText('1. ' + first + ' #1')
  fireEvent.click(last)
  expect((screen.getByText('Скачать все') as HTMLButtonElement).disabled).toBe(true)
  fireEvent.click(last)
  await act(async () => {
    fireEvent.click(screen.getByText('Скачать все'))
  })
  expect(vi.mocked(Download).mock.calls.map(([r]) => r)).toMatchObject([
    { URL: second, Items: '2', Playlist: true, Quality: '720p', Format: 'webm' },
    { URL: first, Items: '1', Playlist: true, Quality: '720p', Format: 'webm' },
  ])
})

test('keeps requested resolution as a ceiling', () => {
  expect(qualityOptions('720p', ['2160p', '1080p', '480p'])).toEqual([
    'best',
    '2160p',
    '1080p',
    '720p',
    '480p',
    'worst',
  ])
  expect(
    createJob(first, { ...settings, audio: true, recode: true, subtitles: 'ru' }, false).request,
  ).toMatchObject({
    Audio: true,
    Format: 'flac',
    Folder: '/downloads',
    Subtitles: '',
    Recode: false,
    Items: '',
  })
})

test('limits parallel work, resumes a paused playlist and keeps its original title', async () => {
  let finish!: (result: typeof complete) => void
  let cancel!: (error: Error) => void
  vi.mocked(Download).mockImplementation(
    () =>
      new Promise((resolve, reject) => {
        finish = resolve
        cancel = reject
      }),
  )
  vi.mocked(Cancel).mockImplementation(async () => {
    cancel(new Error('paused'))
  })
  const { result } = renderHook(() => useQueue(1))
  const job = { ...createJob(first, settings, true), title: 'Playlist' }
  const id = job.request.ID
  const states = () => result.current.jobs.map((j) => j.state)
  act(() => result.current.add([job, createJob(second, settings, false)]))
  expect(states()).toEqual(['running', 'waiting'])
  const progress = vi.mocked(EventsOn).mock.calls[0][1]
  act(() =>
    progress({ title: 'Episode', playlist_index: 1, format_id: '137+140', filesize_approx: 1500000000 }),
  )
  act(() => progress({ _percent_str: '10%', total_bytes: 8000000 }))
  expect(result.current.jobs[0].size).toBe('≈ 1,5 ГБ')
  act(() => progress({ title: 'Episode', playlist_index: 2 }))
  expect(result.current.jobs[0].size).toBeUndefined()
  act(() => progress({ _percent_str: '12%', total_bytes: 8000000 }))
  expect(result.current.jobs[0].size).toBe('8 МБ')
  expect(result.current.jobs[0].currentTitle).toBe('Episode')
  await act(async () => result.current.stop(id, 'paused'))
  expect(states()).toEqual(['paused', 'running'])
  act(() => result.current.retry(id))
  expect(states()).toEqual(['waiting', 'running'])
  await act(async () => finish(complete))
  expect(states()).toEqual(['running', 'done'])
  await act(async () => finish(complete))
  expect(states()).toEqual(['done', 'done'])
  expect(result.current.jobs[0].size).toBe('1,25 ГБ')
  expect(result.current.history[0].bytes).toBe(complete.Bytes)
  expect(result.current.history[0].title).toBe('Playlist')
  expect(Download).toHaveBeenCalledTimes(3)
})

test('recovers malformed storage and ignores invalid record fields', () => {
  window.localStorage.setItem('settings', '{')
  window.localStorage.setItem(
    'history',
    JSON.stringify([{ date: 1e30, title: 'bad', folder: '', format: '' }, null]),
  )
  render(<App defaults={defaults} />)
  expect((screen.getByLabelText('Формат') as HTMLSelectElement).value).toBe('webm')
  fireEvent.click(screen.getByText('История'))
  expect(screen.getByText('Завершённые загрузки появятся здесь.')).toBeTruthy()
  expect(
    readSettings(defaults, { audio: 'true', limit: -1, folder: [], quality: 'bad', theme: 'dark' }),
  ).toEqual({ ...settings, theme: 'dark' })
})

test('keeps settings usable when storage is full', () => {
  vi.spyOn(Storage.prototype, 'setItem').mockImplementation(() => {
    throw new Error('quota')
  })
  vi.spyOn(console, 'warn').mockImplementation(() => {})
  render(<App defaults={defaults} />)
  fireEvent.click(screen.getByText('Аудио'))
  expect(screen.queryByLabelText('Битрейт')).toBeNull()
  expect((screen.getByLabelText('Формат') as HTMLSelectElement).value).toBe('flac')
})

test('preview size follows quality and audio bitrate for every link', async () => {
  vi.useFakeTimers()
  vi.mocked(Inspect).mockImplementation(async (_, url, _browser, _playlist, _format, quality) =>
    new desktop.Preview({
      title: url,
      duration: 100,
      qualities: ['720p', '480p'],
      bytes: quality === '720p' ? 1500000000 : 500000000,
      estimated: quality === '480p',
    }),
  )
  render(<App defaults={{ ...defaults, AudioFormats: ['mp3'], AudioFormat: 'mp3', BitrateFormats: ['mp3'] }} />)
  fireEvent.change(screen.getByLabelText('Ссылки на видео или плейлист'), {
    target: { value: first + '\n' + second },
  })
  const refresh = () => act(() => vi.advanceTimersByTimeAsync(550))
  await refresh()
  expect(screen.getAllByText('1,5 ГБ')).toHaveLength(2)
  fireEvent.change(screen.getByLabelText('Качество'), { target: { value: '480p' } })
  await refresh()
  expect(screen.getAllByText('≈ 500 МБ')).toHaveLength(2)
  fireEvent.click(screen.getByText('Аудио'))
  await refresh()
  expect(screen.getAllByText('≈ 2 МБ')).toHaveLength(2)
  fireEvent.change(screen.getByLabelText('Битрейт'), { target: { value: '320k' } })
  expect(screen.getAllByText('≈ 4 МБ')).toHaveLength(2)
})

test('enables metadata and cover by default and migrates the old defaults only once', () => {
  const disabled = { metadata: false, thumbnail: false }
  const migrated = readSettings(defaults, { ...disabled, quality: '480p' })
  expect(migrated).toMatchObject({ metadata: true, thumbnail: true, quality: '480p' })
  expect(createJob(first, settings, false).request).toMatchObject({ Metadata: true, Thumbnail: true })
  expect(readSettings(defaults, { ...migrated, ...disabled })).toMatchObject(disabled)
  expect(readSettings(defaults, { metadata: true, thumbnail: false }).thumbnail).toBe(false)
})

test('shows an explicit fallback when a video has no known size', async () => {
  vi.useFakeTimers()
  vi.mocked(Inspect).mockResolvedValue(new desktop.Preview({ title: 'Video', bytes: 0 }))
  render(<App defaults={defaults} />)
  fireEvent.change(screen.getByLabelText('Ссылки на видео или плейлист'), {
    target: { value: first },
  })
  await act(() => vi.advanceTimersByTimeAsync(550))
  expect(screen.getByText('Размер неизвестен')).toBeTruthy()
})

test('keeps full preview size in the queue while video and audio download separately', () => {
  vi.mocked(Download).mockImplementation(() => new Promise(() => {}))
  const { result } = renderHook(() => useQueue(1))
  const preview = new desktop.Preview({ title: 'Video', bytes: 1699531340, estimated: true })
  const job = createJob(first, settings, false, { preview })
  act(() => result.current.add([job, createJob(second, settings, false, { preview })]))
  const progress = vi.mocked(EventsOn).mock.calls[0][1]
  act(() => progress({ title: 'Video', format_id: 'dash-6+dash-11' }))
  act(() => progress({ _percent_str: '7.1%', total_bytes: 1458381209 }))
  act(() => progress({ _percent_str: '2%', total_bytes: 241150131 }))
  expect(result.current.jobs.map((j) => j.size)).toEqual(['≈ 1,7 ГБ', '≈ 1,7 ГБ'])
  expect(Inspect).not.toHaveBeenCalled()
})

test('looks up split size when download starts before the preview', async () => {
  vi.mocked(Download).mockImplementation(() => new Promise(() => {}))
  vi.mocked(Inspect).mockResolvedValue(new desktop.Preview({ bytes: 1053799064 }))
  const { result } = renderHook(() => useQueue(1))
  act(() => result.current.add([createJob(first, settings, false)]))
  const progress = vi.mocked(EventsOn).mock.calls[0][1]
  await act(async () => progress({ title: 'Video', format_id: 'dash-5+dash-11' }))
  expect(result.current.jobs[0].size).toBe('≈ 1,05 ГБ')
})
