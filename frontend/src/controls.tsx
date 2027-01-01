import { useId, useRef } from 'react'
import { ChevronDown, CircleQuestionMark } from 'lucide-react'
const labels: Record<string, string> = {
  best: 'Лучшее доступное',
  worst: 'Минимальное',
  auto: 'Авто',
  original: 'Оригинал',
  '2160p': '2160p · 4K',
  '4320p': '4320p · 8K',
  '': 'Без авторизации',
  chrome: 'Chrome',
  firefox: 'Firefox',
  safari: 'Safari',
  edge: 'Edge',
}
export function Select({
  label,
  value,
  options,
  change,
}: {
  label: string
  value: string
  options: string[]
  change: (v: string) => void
}) {
  return (
    <label className="field">
      {label}
      <span className="select">
        <select value={value} onChange={(e) => change(e.target.value)}>
          {options.map((v) => (
            <option key={v} value={v}>
              {labels[v] ??
                (v.endsWith('k')
                  ? v.slice(0, -1) + ' кбит/с'
                  : /^\d+p$/.test(v)
                    ? v
                    : v.toUpperCase())}
            </option>
          ))}
        </select>
        <ChevronDown size={16} />
      </span>
    </label>
  )
}

export function Help({ label, text }: { label: string; text: string }) {
  const id = useId()
  const tip = useRef<HTMLSpanElement>(null)

  function show(button: HTMLButtonElement) {
    const box = button.getBoundingClientRect()
    const popup = tip.current!
    popup.showPopover()
    popup.style.left = box.left + box.width / 2 - popup.offsetWidth / 2 + 'px'
    const above = box.top - popup.offsetHeight - 6
    popup.style.top = (above > 8 ? above : box.bottom + 6) + 'px'
  }

  return (
    <>
      <button
        type="button"
        className="help"
        aria-label={'Справка: ' + label}
        aria-describedby={id}
        onMouseEnter={(e) => show(e.currentTarget)}
        onFocus={(e) => show(e.currentTarget)}
        onClick={(e) => show(e.currentTarget)}
        onMouseLeave={() => tip.current?.hidePopover()}
        onBlur={() => tip.current?.hidePopover()}
      >
        <CircleQuestionMark size={16} />
      </button>
      <span className="tooltip" id={id} ref={tip} popover="auto" role="tooltip">
        {text}
      </span>
    </>
  )
}

export function Toggle({
  label,
  help,
  value,
  change,
}: {
  label: string
  help?: string
  value: boolean
  change: (v: boolean) => void
}) {
  const id = useId()
  return (
    <div className="toggle">
      <label htmlFor={id}>{label}</label>
      {help && <Help label={label} text={help} />}
      <input id={id} type="checkbox" checked={value} onChange={(e) => change(e.target.checked)} />
    </div>
  )
}
