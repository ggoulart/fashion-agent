import { useRef } from 'react'
import type { Dimension } from '../../domain/browse.ts'
import { plural } from '../../domain/names.ts'

export function Filter({ d, found, onToggle }: { d: Dimension; found: number; onToggle: (value: string) => void }) {
  const details = useRef<HTMLDetailsElement>(null)
  const close = () => { if (details.current) { details.current.open = false; details.current.querySelector('summary')?.focus() } }
  return <details name="filter" className={d.chosen ? 'on' : undefined} ref={details} onKeyDown={e => { if (e.key === 'Escape' && details.current?.open) close() }}>
    <summary>{d.label}{d.chosen > 0 && ` (${d.chosen})`}</summary>
    <fieldset><legend>{d.label}</legend>
      <div className="options">{d.options.map(o => <label key={o.value}><input type="checkbox" checked={o.checked} onChange={() => onToggle(o.value)} />{o.value}</label>)}</div>
      <button type="button" className="btn" onClick={close}>Ver {plural(found, 'peça', 'peças')}</button></fieldset></details>
}
