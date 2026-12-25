import { type RefObject, useEffect, useState } from 'react'

export function useRow(row: RefObject<HTMLElement | null>, items: number) {
  const [place, setPlace] = useState({ now: 0, atStart: true, atEnd: false })
  useEffect(() => {
    const el = row.current
    if (!el) return
    const look = () => {
      const left = el.scrollLeft, end = el.scrollWidth - el.clientWidth
      const atStart = left < 2, atEnd = left > end - 2
      const now = atEnd && !atStart ? items - 1 : Math.round(left / step(el))
      setPlace(was => (was.now === now && was.atStart === atStart && was.atEnd === atEnd ? was : { now, atStart, atEnd }))
    }
    const resized = new ResizeObserver(look)
    resized.observe(el)
    el.addEventListener('scroll', look, { passive: true })
    return () => { resized.disconnect(); el.removeEventListener('scroll', look) }
  }, [row, items])

  const turn = (way: 1 | -1) => {
    const el = row.current
    if (el) el.scrollBy({ left: way * step(el) * Math.max(1, Math.floor(el.clientWidth / step(el))) })
  }
  return { ...place, turn }
}

function step(el: HTMLElement): number {
  const [first, second] = [...el.children] as HTMLElement[]
  return first && second ? second.offsetLeft - first.offsetLeft : el.clientWidth
}
