import type { PreviewResult } from './source'

type Props = {
  result: PreviewResult
  title?: string
  onChange: (selected?: number[]) => void
}

export function PlaylistSelection({ result, title, onChange }: Props) {
  const entries = result.preview?.entries?.filter(Boolean) ?? []
  if (!entries.length) return null
  const indices = entries.map((e) => e.playlist_index)
  const selected = result.selected ?? indices
  const all = selected.length === indices.length
  function select(values: number[]) {
    onChange(values.length === indices.length ? undefined : values)
  }
  return (
    <>
      {title && <h2 className="playlist-name">{title}</h2>}
      <div className="entries">
        <button onClick={() => select(all ? [] : indices)}>
          {all ? 'Снять выделение' : 'Выбрать все'}
          <span>
            {selected.length} из {indices.length}
          </span>
        </button>
        {entries.map((e) => (
          <label key={e.playlist_index}>
            <input
              type="checkbox"
              checked={selected.includes(e.playlist_index)}
              onChange={(ev) =>
                select(
                  ev.target.checked
                    ? [...selected, e.playlist_index].sort((a, b) => a - b)
                    : selected.filter((n) => n !== e.playlist_index),
                )
              }
            />
            <span>
              {e.playlist_index}. {e.title}
            </span>
          </label>
        ))}
      </div>
    </>
  )
}
