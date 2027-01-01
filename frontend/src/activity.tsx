import { useState } from 'react'
import {
  Music2,
  Film,
  FolderOpen,
  Pause,
  Play,
  RotateCcw,
  X,
  ChevronRight,
  Search,
  Trash2,
} from 'lucide-react'
import { fileSize, type Job, type useQueue } from './queue'

type OpenFolder = { open: (folder: string) => void }
type QueueState = ReturnType<typeof useQueue>
type Actions = OpenFolder & Pick<QueueState, 'stop' | 'retry' | 'remove'>
type HistoryProps = OpenFolder & Pick<QueueState, 'history' | 'clearHistory'>
const states = {
  waiting: 'В очереди',
  running: 'Загрузка',
  paused: 'На паузе',
  cancelled: 'Отменено',
  failed: 'Ошибка',
  done: 'Готово',
}

function Transfer({ job, open, stop, retry: restart, remove }: Actions & { job: Job }) {
  const { request: r, state, percent, detail, metrics, folder } = job
  const running = state === 'running'
  const title = running && job.currentTitle ? job.currentTitle : job.title
  const canCancel = running || state === 'waiting'
  const retry = state === 'paused' ? 'Продолжить' : 'Повторить'
  return (
    <article data-state={state}>
      <span className="media-icon">{r.Audio ? <Music2 /> : <Film />}</span>
      <div>
        <strong title={title}>{title}</strong>
        <small className="facts">
          <span>{r.Format.toUpperCase()}</span>
          {(job.size || running || state === 'waiting') && (
            <span>{job.size ?? 'Размер пока неизвестен'}</span>
          )}
          {state !== 'paused' && state !== 'done' && <span className="state">{states[state]}</span>}
          {detail && state !== 'failed' && <span>{detail}</span>}
          {running && metrics?.map((part, i) => <span key={i}>{part}</span>)}
        </small>
        {state === 'failed' && detail && (
          <details className="diagnostic">
            <summary>Причина ошибки</summary>
            {detail}
          </details>
        )}
        {running && <progress aria-label={'Загрузка ' + title} max={100} value={percent} />}
      </div>
      <div className="tools">
        {folder && (
          <button title="Открыть папку" onClick={() => open(folder)}>
            <FolderOpen />
          </button>
        )}
        {running && (
          <button title="Приостановить" onClick={() => stop(r.ID, 'paused')}>
            <Pause />
          </button>
        )}
        {['paused', 'failed', 'cancelled'].includes(state) && (
          <button title={retry} onClick={() => restart(r.ID)}>
            {state === 'paused' ? <Play /> : <RotateCcw />}
          </button>
        )}
        <button
          title={canCancel ? 'Отменить' : 'Убрать из очереди'}
          onClick={() => (canCancel ? stop(r.ID, 'cancelled') : remove(r.ID))}
        >
          <X />
        </button>
      </div>
    </article>
  )
}

export function Queue({ jobs: allJobs, ...actions }: Actions & { jobs: Job[] }) {
  if (!allJobs.length) return <p className="empty">В очереди нет загрузок.</p>
  const groups = [
    { name: 'В работе', states: ['running', 'waiting'] },
    { name: 'На паузе', states: ['paused'] },
    { name: 'Ошибки и отмены', states: ['failed', 'cancelled'] },
    { name: 'Завершены', states: ['done'] },
  ]
  return (
    <>
      {groups.map((group) => {
        const jobs = allJobs.filter((j) => group.states.includes(j.state))
        return (
          jobs.length > 0 && (
            <div key={group.name} className="group">
              <h2>
                {group.name} <span>{jobs.length}</span>
              </h2>
              {jobs.map((job) => (
                <Transfer key={job.request.ID} job={job} {...actions} />
              ))}
            </div>
          )
        )
      })}
    </>
  )
}

export function HistoryPage({ history, clearHistory, open }: HistoryProps) {
  const [search, setSearch] = useState('')
  const [confirm, setConfirm] = useState(false)
  const [limit, setLimit] = useState(10)
  if (!history.length) return <p className="empty">Завершённые загрузки появятся здесь.</p>
  const results = history.filter((x) => x.title.toLowerCase().includes(search.toLowerCase()))
  return (
    <>
      {confirm ? (
        <div className="url">
          <span style={{ flex: 1 }}>Удалить все записи? Файлы останутся на диске.</span>
          <button onClick={() => setConfirm(false)}>Отмена</button>
          <button
            onClick={() => {
              clearHistory()
              setConfirm(false)
            }}
          >
            Удалить записи
          </button>
        </div>
      ) : (
        <div className="url">
          <Search size={18} />
          <input
            aria-label="Поиск по названию"
            placeholder="Поиск по названию"
            value={search}
            onChange={(e) => {
              setSearch(e.target.value)
              setLimit(10)
            }}
          />
          <button onClick={() => setConfirm(true)}>
            <Trash2 size={16} />
            Очистить историю
          </button>
        </div>
      )}
      {!results.length && <p className="hint">Ничего не найдено. Попробуйте другое название.</p>}
      {results.slice(0, limit).map((x, i) => (
        <button
          className="history-row"
          key={i}
          title="Открыть папку"
          onClick={() => open(x.folder)}
        >
          <span>
            <strong title={x.title}>{x.title}</strong>
            <small className="facts">
              <span>{x.format.toUpperCase()}</span>
              {!!x.bytes && <span>{fileSize(x.bytes)}</span>}
              <time dateTime={new Date(x.date).toISOString()}>
                {new Date(x.date).toLocaleString('ru')}
              </time>
            </small>
          </span>
          <ChevronRight size={18} />
        </button>
      ))}
      {results.length > limit && (
        <button className="more" onClick={() => setLimit((n) => n + 10)}>
          Показать ещё
        </button>
      )}
    </>
  )
}
