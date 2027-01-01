import { createRoot } from 'react-dom/client'
import { Defaults } from '../wailsjs/go/desktop/App'
import { App } from './App'
import './style.css'

const root = createRoot(document.getElementById('root')!)
Defaults()
  .then((defaults) => root.render(<App defaults={defaults} />))
  .catch((error) =>
    root.render(<p role="alert">Не удалось загрузить настройки: {String(error)}</p>),
  )
