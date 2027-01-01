import { ChevronDown, Download, Film, Folder, Music2 } from 'lucide-react'
import type { Ref } from 'react'
import type { desktop } from '../wailsjs/go/models'
import { Help, Select, Toggle } from './controls'
import { Source } from './source'
import { PlaylistSelection } from './PlaylistSelection'
import { bitrates, type Preferences } from './useSettings'
import type { useDownloadForm } from './useDownloadForm'

type Props = Preferences & {
  defaults: desktop.Defaults
  form: ReturnType<typeof useDownloadForm>
  active: boolean
  notify: (message: string) => void
  submitButton: Ref<HTMLButtonElement>
  shortcut: string
}
export function DownloadPage({
  settings,
  patch,
  choose,
  defaults,
  form,
  active,
  notify,
  submitButton,
  shortcut,
}: Props) {
  const { sourceProps, select, qualities, reason, submit } = form
  const { urls, results, playlist } = sourceProps
  const { audio, folder, quality } = settings
  const format = audio ? settings.audioFormat : settings.videoFormat
  const usesBitrate = defaults.BitrateFormats.includes(format)
  const folderLabel = folder ? 'Изменить папку сохранения: ' + folder : 'Выбрать папку'
  function actionLabel() {
    if (active) return 'Добавить в очередь'
    if (urls.length > 1) return 'Скачать все'
    if (playlist) return 'Скачать плейлист'
    return audio ? 'Скачать аудио' : 'Скачать видео'
  }
  const options = (
    <div className="options">
      <Toggle
        label="Встроить метаданные"
        help="Добавляет название, автора и другие доступные сведения в свойства файла."
        value={settings.metadata}
        change={(metadata) => patch({ metadata })}
      />
      <Toggle
        label="Сохранить обложку"
        help="Сохраняет обложку видео отдельным изображением в той же папке."
        value={settings.thumbnail}
        change={(thumbnail) => patch({ thumbnail })}
      />
      {!audio && (
        <>
          <Toggle
            label="Перекодировать при смене контейнера"
            help="Включите, если исходные кодеки несовместимы с выбранным форматом. Перекодирование занимает больше времени и может снизить качество."
            value={settings.recode}
            change={(recode) => patch({ recode })}
          />
          <div className="field">
            <label htmlFor="subtitles">Языки субтитров</label>
            <Help
              label="Языки субтитров"
              text="Введите коды языков через запятую, например ru,en. Субтитры сохранятся отдельными файлами. Пустое поле отключает их загрузку."
            />
            <input
              id="subtitles"
              placeholder="Например, ru,en"
              value={settings.subtitles}
              onChange={(e) => patch({ subtitles: e.target.value })}
            />
          </div>
        </>
      )}
    </div>
  )
  return (
    <>
      <section className="content">
        <h1>Новая загрузка</h1>
        {!!defaults.Missing.length && (
          <div className="warning">
            Не найдены {defaults.Missing.join(', ')}. Проверьте, установлены ли эти программы.
          </div>
        )}
        <Source {...sourceProps} notify={notify} />
        <div className="modes" role="group" aria-label="Содержимое файла">
          {[false, true].map((a) => (
            <button key={String(a)} aria-pressed={a === audio} onClick={() => patch({ audio: a })}>
              {a ? <Music2 size={18} /> : <Film size={18} />}
              {a ? 'Аудио' : 'Видео'}
            </button>
          ))}
        </div>
        <div className="fields">
          <Select
            label="Формат"
            value={format}
            options={audio ? defaults.AudioFormats : defaults.VideoFormats}
            change={(v) => patch(audio ? { audioFormat: v } : { videoFormat: v })}
          />
          {audio ? (
            usesBitrate && (
              <Select
                label="Битрейт"
                value={settings.bitrate}
                options={bitrates}
                change={(bitrate) => patch({ bitrate })}
              />
            )
          ) : (
            <Select
              label="Качество"
              value={quality}
              options={qualities}
              change={(quality) => patch({ quality })}
            />
          )}
        </div>
        {playlist &&
          urls.map((url) => {
            const result = results.get(url)
            return (
              result && (
                <PlaylistSelection
                  key={url}
                  result={result}
                  title={urls.length > 1 ? result.preview?.title || url : undefined}
                  onChange={(items) => select(url, items)}
                />
              )
            )
          })}
        <details
          onToggle={(e) => {
            if (e.currentTarget.open) e.currentTarget.scrollIntoView({ block: 'nearest' })
          }}
        >
          <summary>
            Дополнительно
            <ChevronDown size={16} />
          </summary>
          {options}
        </details>
      </section>
      <footer className="content">
        <button className="choose" title={folderLabel} aria-label={folderLabel} onClick={choose}>
          <Folder size={18} />
          <span dir="rtl">
            <bdi dir="ltr">{folder || folderLabel}</bdi>
          </span>
        </button>
        <button
          ref={submitButton}
          className="primary"
          disabled={!!reason}
          onClick={submit}
          title={reason || shortcut + 'Enter'}
        >
          <Download size={18} />
          {actionLabel()}
        </button>
      </footer>
    </>
  )
}
