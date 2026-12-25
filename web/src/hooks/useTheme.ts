import { useSyncExternalStore } from 'react'

export const themes = [{ id: 'light', name: 'Claro' }, { id: 'dark', name: 'Escuro' }, { id: 'rose', name: 'Rosé' }] as const
export type ThemeID = (typeof themes)[number]['id']

const listeners = new Set<() => void>()
const root = document.documentElement

export function chooseTheme(id: ThemeID) {
  const secure = location.protocol === 'https:' ? ';secure' : ''
  document.cookie = `theme=${id};path=/;max-age=31536000;samesite=lax${secure}`
  root.dataset.theme = id
  listeners.forEach(l => l())
}

// useTheme starts with the theme that the server wrote in the page, from the cookie.
export const useTheme = () => useSyncExternalStore(
  listener => { listeners.add(listener); return () => { listeners.delete(listener) } },
  () => root.dataset.theme as ThemeID,
)
