import { useEffect, useRef, useState } from 'react'
import { AlertCircle, FolderOpen, Settings2 } from 'lucide-react'
import { ShowFolder } from '../wailsjs/go/desktop/App'
import type { desktop } from '../wailsjs/go/models'
import { Queue, HistoryPage } from './activity'
import { DownloadPage } from './DownloadPage'
import { SettingsPage } from './SettingsPage'
import { useQueue, type Job } from './queue'
import { useSettings } from './useSettings'
import { useDownloadForm } from './useDownloadForm'

const pages = {
  download: 'Новая загрузка',
  queue: 'Очередь',
  history: 'История',
  settings: 'Настройки',
}
type Page = keyof typeof pages
const order = Object.keys(pages) as Page[]
const mac = navigator.platform.startsWith('Mac')
const shortcut = mac ? '⌘' : 'Ctrl+'

export function App({ defaults }: { defaults: desktop.Defaults }) {
  const [page, setPage] = useState<Page>('download')
  const [message, setMessage] = useState('')
  const submitButton = useRef<HTMLButtonElement>(null)
  const preferences = useSettings(defaults, setMessage)
  const { folder, limit } = preferences.settings
  const queue = useQueue(limit)
  function enqueue(jobs: Job[]) {
    queue.add(jobs)
    setPage('queue')
  }
  const form = useDownloadForm(preferences.settings, enqueue)
  const active = queue.jobs.filter((j) => ['waiting', 'running'].includes(j.state)).length
  useEffect(() => {
    if (!message) return
    const timer = setTimeout(() => setMessage(''), 5000)
    return () => clearTimeout(timer)
  }, [message])
  const open = (dir: string) => ShowFolder(dir).catch((e) => setMessage(String(e)))
  useEffect(() => {
    function keyDown(event: KeyboardEvent) {
      if (!(mac ? event.metaKey : event.ctrlKey) || event.altKey || event.shiftKey) return
      if (event.key === 'Enter' && page === 'download') {
        event.preventDefault()
        submitButton.current?.click()
      }
      if (['1', '2', '3', '4'].includes(event.key)) {
        event.preventDefault()
        setPage(order[Number(event.key) - 1])
      }
    }
    window.addEventListener('keydown', keyDown)
    return () => window.removeEventListener('keydown', keyDown)
  }, [page])
  function navigation(key: Page) {
    return {
      title: pages[key] + ' (' + shortcut + (order.indexOf(key) + 1) + ')',
      'aria-current': page === key ? ('page' as const) : undefined,
      onClick: () => setPage(key),
    }
  }
  return (
    <div className="shell">
      <header>
        <nav aria-label="Разделы">
          {order
            .filter((key) => key !== 'settings')
            .map((key) => (
              <button key={key} {...navigation(key)}>
                {pages[key]}
                {key === 'queue' && active > 0 && <b>{active}</b>}
              </button>
            ))}
        </nav>
        <div className="utilities">
          <button
            aria-label="Открыть папку"
            title={'Открыть папку: ' + folder}
            onClick={() => open(folder)}
          >
            <FolderOpen size={18} />
          </button>
          <button {...navigation('settings')} aria-label={pages.settings}>
            <Settings2 size={18} />
          </button>
        </div>
      </header>
      <main key={page}>
        {page === 'download' ? (
          <DownloadPage
            {...preferences}
            defaults={defaults}
            form={form}
            active={active > 0}
            notify={setMessage}
            submitButton={submitButton}
            shortcut={shortcut}
          />
        ) : (
          <section className="content">
            <h1>{pages[page]}</h1>
            {page === 'queue' && (
              <Queue
                jobs={queue.jobs}
                open={open}
                stop={queue.stop}
                retry={queue.retry}
                remove={queue.remove}
              />
            )}
            {page === 'history' && (
              <HistoryPage history={queue.history} clearHistory={queue.clearHistory} open={open} />
            )}
            {page === 'settings' && <SettingsPage {...preferences} />}
          </section>
        )}
      </main>
      {message && (
        <div className="toast" role="alert">
          <AlertCircle size={17} />
          {message}
        </div>
      )}
    </div>
  )
}
