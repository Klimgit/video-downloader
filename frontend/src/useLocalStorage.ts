import { useEffect, useState } from 'react'

export function useLocalStorage<T>(key: string, fallback: T, decode: (value: unknown) => T) {
  const [value, setValue] = useState<T>(() => {
    try {
      const saved = window.localStorage.getItem(key)
      return saved ? decode(JSON.parse(saved)) : fallback
    } catch {
      return fallback
    }
  })
  useEffect(() => {
    try {
      window.localStorage.setItem(key, JSON.stringify(value))
    } catch (error) {
      console.warn('Не удалось сохранить данные', key, error)
    }
  }, [key, value])
  return [value, setValue] as const
}
