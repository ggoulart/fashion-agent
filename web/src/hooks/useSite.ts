import { createContext, useContext } from 'react'
import type { Account, Closet } from '../domain/types.ts'

export type Site = { account: Account; closet: Closet; openMenu: () => void }

export const SiteContext = createContext<Site | null>(null)

export function useSite(): Site {
  const site = useContext(SiteContext)
  if (!site) throw new Error('outside a closet')
  return site
}
