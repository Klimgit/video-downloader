import { Folder, Monitor, Moon, Sun } from 'lucide-react'
import { Select } from './controls'
import { browsers, themes, limits, type Preferences } from './useSettings'

export function SettingsPage({ settings, patch, choose }: Preferences) {
  const { folder, browser } = settings
  return (
    <>
      <h2>Оформление</h2>
      <div className="modes">
        {[Monitor, Sun, Moon].map((Icon, i) => {
          const theme = themes[i]
          return (
            <button
              key={theme}
              aria-pressed={settings.theme === theme}
              onClick={() => patch({ theme })}
            >
              <Icon size={16} />
              {['Системное', 'Светлое', 'Тёмное'][i]}
            </button>
          )
        })}
      </div>
      <h2>Папка сохранения</h2>
      <div className="destination">
        <Folder size={19} />
        <span title={folder}>{folder}</span>
        <button onClick={choose}>Изменить</button>
      </div>

      <div className="fields">
        <Select
          label="Параллельные загрузки"
          value={String(settings.limit)}
          options={limits}
          change={(n) => patch({ limit: Number(n) })}
        />
        <Select
          label="Cookies из браузера"
          value={browser}
          options={browsers}
          change={(browser) => patch({ browser })}
        />
      </div>
      <p className="hint">
        Для видео с ограниченным доступом выберите браузер, в котором вы вошли в аккаунт.
      </p>
    </>
  )
}
