import { useState } from 'react'
import type { Dimension } from '../../domain/browse.ts'

const few = 8

export function Filter({ d, onToggle }: { d: Dimension; onToggle: (value: string) => void }) {
  const folds = d.options.length > few + 2
  const main = folds ? d.options.slice(0, few) : d.options, more = folds ? d.options.slice(few) : []
  const chips = (options: Dimension['options']) => <div className="chips">{options.map(o =>
    <label className="chip" key={o.value}><input type="checkbox" checked={o.checked} onChange={() => onToggle(o.value)} /><span>{o.value}</span></label>)}</div>
  const [start] = useState(() => more.some(o => o.checked))
  return <fieldset><legend>{d.label}</legend>{chips(main)}
    {more.length > 0 && <details className="more" open={start}><summary>ver todas (+{more.length})</summary>{chips(more)}</details>}</fieldset>
}
