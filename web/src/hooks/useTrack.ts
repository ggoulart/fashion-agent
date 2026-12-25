import { useRef, useState } from 'react'

// useTrack follows which photo of a sliding row is shown.
export function useTrack() {
  const ref = useRef<HTMLDivElement>(null)
  const [now, setNow] = useState(0)
  const onScroll = () => { const t = ref.current; if (t) setNow(Math.round(t.scrollLeft / (t.clientWidth || 1))) }
  const go = (i: number) => { const t = ref.current; t?.scrollTo({ left: t.clientWidth * i }) }
  return { track: { ref, onScroll, tabIndex: 0, role: 'group', 'aria-label': 'Fotos' }, now, go }
}
