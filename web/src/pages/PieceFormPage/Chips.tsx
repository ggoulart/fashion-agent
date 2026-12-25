import type { ReactNode } from 'react'
import { swatch } from './swatches.ts'

export function Chips({ label, names, chosen, withSwatch, onToggle, children }: {
  label: string; names: string[]; chosen: string[]; withSwatch?: boolean; onToggle: (name: string) => void; children?: ReactNode
}) {
  return <div className="e-field" role="group" aria-label={label}><span className="e-label">{label}</span>
    <div className="e-chips">
      {names.map(n => <button type="button" key={n} className="e-chip" aria-pressed={chosen.includes(n)} onClick={() => onToggle(n)}>
        {withSwatch && swatch(n) && <i style={{ background: swatch(n) }} />}{n}</button>)}
      {children}
    </div></div>
}
