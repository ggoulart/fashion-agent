import type { ReactNode } from 'react'
import { useSite } from '../hooks/useSite.ts'

export function MenuButton({ children }: { children: ReactNode }) {
  const { openMenu } = useSite()
  return <button type="button" className="open-menu" aria-label="Abrir o menu" onClick={openMenu}>{children}</button>
}
