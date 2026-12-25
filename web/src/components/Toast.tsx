import { useEffect, useState, useSyncExternalStore } from 'react'
import { useLocation, useNavigate } from 'react-router'
import { messageOf, undo } from '../api/client.ts'
import { afterChange } from '../api/store.ts'

type Notice = { text: string; undo?: { slug: string; change: number } }

let notice: Notice | null = null
let waiting = false
const listeners = new Set<() => void>()
const tell = () => listeners.forEach(l => l())

export function show(next: Notice | null) {
  notice = next
  waiting = false
  tell()
}

// showNext waits for the next page.
export function showNext(next: Notice) {
  notice = next
  waiting = true
}

function arrived() {
  if (!waiting) notice = null
  waiting = false
  tell()
}

export function Toast() {
  const now = useSyncExternalStore(l => { listeners.add(l); return () => { listeners.delete(l) } }, () => (waiting ? null : notice))
  const page = useLocation().pathname, navigate = useNavigate()
  const [busy, setBusy] = useState(false)
  useEffect(arrived, [page])
  if (!now) return null

  async function takeBack({ slug, change }: { slug: string; change: number }) {
    setBusy(true)
    try {
      const saved = await undo(slug, change)
      const to = saved.removed ? `/${slug}/` : `/${slug}/pieces/${saved.piece}`
      if (to !== page && saved.removed) { showNext({ text: 'Mudança desfeita' }); await navigate(to, { replace: true }) }
      await afterChange(slug)
      if (to !== page && !saved.removed) { showNext({ text: 'Mudança desfeita' }); await navigate(to) }
      if (to === page) show({ text: 'Mudança desfeita' })
    } catch (e) {
      show({ text: messageOf(e) })
    } finally {
      setBusy(false)
    }
  }

  return <div className="e-toast" role="status"><span>{now.text}</span>
    {now.undo && <button type="button" disabled={busy} onClick={() => takeBack(now.undo!)}>Desfazer</button>}
    <button type="button" aria-label="Fechar" onClick={() => show(null)}>×</button></div>
}
