import { useEffect, useSyncExternalStore } from 'react'
import type { Account, Closet } from '../domain/types.ts'
import { accountPath, closetPath, read, Refused } from './client.ts'

type Entry<T> = { data?: T; error?: Refused; at: number }

const staleAfter = 15_000
const nothing: Entry<never> = { at: 0 }

const kept = new Map<string, Entry<Account | Closet>>()
const reading = new Map<string, Promise<void>>()
const listeners = new Set<() => void>()

function subscribe(listener: () => void) {
  listeners.add(listener)
  return () => { listeners.delete(listener) }
}

async function load(path: string) {
  let next: Entry<Account | Closet>
  try {
    next = { data: await read(path), at: Date.now() }
  } catch (e) {
    const error = e instanceof Refused ? e : new Refused('Não foi possível abrir o closet agora.')
    const old = kept.get(path)?.data
    // What is already open stays, with the form being filled in it.
    next = old && error.status !== 404 ? { data: old, at: Date.now() } : { error, at: Date.now() }
  }
  kept.set(path, next)
  listeners.forEach(l => l())
}

function refresh(path: string): Promise<void> {
  const now = reading.get(path) ?? load(path).finally(() => reading.delete(path))
  reading.set(path, now)
  return now
}

function useKept<T extends Account | Closet>(path: string): Entry<T> {
  const entry = useSyncExternalStore(subscribe, () => kept.get(path) ?? nothing) as Entry<T>
  useEffect(() => {
    // Claude may have changed the closet while this page was away.
    const check = () => {
      if (document.visibilityState === 'visible' && Date.now() - (kept.get(path)?.at ?? 0) > staleAfter) void refresh(path)
    }
    check()
    document.addEventListener('visibilitychange', check)
    return () => document.removeEventListener('visibilitychange', check)
  }, [path])
  return entry
}

export const useAccount = () => useKept<Account>(accountPath)
export const useClosetData = (slug: string) => useKept<Closet>(closetPath(slug))

// prepareClosets reads the closets that were not opened yet, so that going to
// one shows it at once.
export function prepareClosets(slugs: string[]) {
  for (const path of slugs.map(closetPath)) if (!kept.get(path)?.data) void refresh(path)
}

// afterChange reads again what a change made old. One already being read may
// be from before the change, so it is waited for first.
export async function afterChange(slug: string) {
  const paths = [closetPath(slug), accountPath]
  await Promise.all(paths.map(p => reading.get(p)))
  await Promise.all(paths.map(refresh))
}
