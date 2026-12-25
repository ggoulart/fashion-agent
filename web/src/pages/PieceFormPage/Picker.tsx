import { useEffect, useRef, useState } from 'react'
import { Icon } from '../../components/Icon.tsx'
import { fold } from '../../domain/names.ts'
import { swatch } from './swatches.ts'

export type Section = { title?: string; names: string[] }

type Props = {
  title: string
  sections: Section[]
  chosen: string[]
  many?: boolean
  colors?: boolean
  none?: string
  onToggle: (name: string) => void
  onCreate?: (name: string) => void
  onClose: () => void
}

export function Picker({ title, sections, chosen, many, colors, none, onToggle, onCreate, onClose }: Props) {
  const dialog = useRef<HTMLDialogElement>(null)
  const [text, setText] = useState('')
  useEffect(() => { dialog.current?.showModal() }, [])

  const close = () => dialog.current?.close()
  const pick = (name: string) => { onToggle(name); if (!many) close() }
  const wanted = fold(text)
  const found = sections
    .map(s => ({ ...s, names: s.names.filter(n => fold(n).includes(wanted)) }))
    .filter(s => s.names.length)
  const isNew = onCreate && wanted && !sections.some(s => s.names.some(n => fold(n) === wanted))

  return (
    <dialog className="e-sheet" ref={dialog} aria-label={title} onClose={onClose}
      onClick={e => { if (e.target === dialog.current) close() }}>
      <div className="e-sheet-in">
        <header><h2>{title}</h2><button type="button" className="e-x" aria-label="Fechar" onClick={close}><Icon name="close" /></button></header>
        <label className="e-find"><Icon name="lens" size={20} />
          <input value={text} onChange={e => setText(e.target.value)} placeholder="Buscar" aria-label={`Buscar em ${title}`}
            onKeyDown={e => { if (e.key === 'Enter') e.preventDefault() }} />
        </label>
        <div className="e-options">
          {isNew && <button type="button" className="e-new" onClick={() => { onCreate(text.trim()); setText(''); if (!many) close() }}>
            <Icon name="plus" size={20} />Criar “{text.trim()}”</button>}
          {none && !wanted && chosen.length > 0 && <button type="button" className="e-option" onClick={() => pick('')}>{none}</button>}
          {found.map((s, i) => (
            <div key={s.title ?? i} role="group" aria-label={s.title ?? title}>
              {s.title && <h3>{s.title}</h3>}
              <div className={colors ? 'e-colors' : undefined}>
                {s.names.map(n => {
                  const on = chosen.includes(n)
                  return colors
                    ? <button type="button" key={n} aria-pressed={on} onClick={() => pick(n)}>
                        <i style={{ background: swatch(n) }}>{on ? <span><Icon name="check" size={16} /></span> : swatch(n) ? null : '?'}</i>{n}</button>
                    : <button type="button" key={n} className="e-option" aria-pressed={on} onClick={() => pick(n)}>{n}{on && <Icon name="check" />}</button>
                })}
              </div>
            </div>
          ))}
          {!found.length && !isNew && <p className="e-hint">Nada com esse nome.</p>}
        </div>
        {many && <button type="button" className="e-btn" onClick={close}>Pronto{chosen.length > 0 && ` (${chosen.length})`}</button>}
      </div>
    </dialog>
  )
}
