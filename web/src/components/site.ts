import { createContext, useContext } from 'react'
import { useLocation, useNavigate } from 'react-router'
import type { Account, Closet } from '../model/types.ts'

export type Site = { account: Account; closet: Closet }

export const SiteContext = createContext<Site | null>(null)

export function useSite(): Site {
  const site = useContext(SiteContext)
  if (!site) throw new Error('outside a closet')
  return site
}

// useBack returns to the page before, or to the address if this one was
// opened directly.
export function useBack(otherwise: string) {
  const navigate = useNavigate(), first = useLocation().key === 'default'
  return () => { void (first ? navigate(otherwise, { replace: true }) : navigate(-1)) }
}
