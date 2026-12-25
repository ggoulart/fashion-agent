import { type FormEvent, type ReactNode, useEffect, useMemo, useRef, useState } from 'react'
import { useBlocker, useLocation, useNavigate } from 'react-router'
import { createCategory, messageOf, removePiece, type Saved, savePiece, sendPhoto } from '../../api/client.ts'
import { afterChange } from '../../api/store.ts'
import { Icon } from '../../components/Icon.tsx'
import { useBack } from '../../components/site.ts'
import { showNext } from '../../components/toast.tsx'
import { layers } from '../../model/facts.ts'
import { blank, byHeat, changes, detailsOf, type Fields, firstOf, fullLink, maxPhotos, maxWarmth, type Row, toggle } from '../../model/form.ts'
import { centsOf, priceText } from '../../model/money.ts'
import { byUse, compareNames } from '../../model/names.ts'
import type { Closet, Piece } from '../../model/types.ts'
import { Photos } from './Photos.tsx'
import { Picker } from './Picker.tsx'
import { swatch } from './swatches.ts'

type Draft = Omit<Fields, 'priceCents' | 'official' | 'details'> & { price: string; fromShop: string; rows: Row[] }
type Errors = { [field in 'photos' | 'name' | 'type' | 'price' | 'form']?: string }

const draftOf = (p: Fields): Draft => ({
  ...p, price: priceText(p.priceCents), fromShop: p.official ? p.photos[0] ?? '' : '',
  rows: Object.entries(p.details).map(([label, value], key) => ({ key, label, value })),
})

const pieceOf = ({ price, fromShop, rows, ...d }: Draft): Fields => ({
  ...d, name: d.name.trim(), doubt: d.doubt.trim(), linkText: d.linkText.trim(), link: fullLink(d.link), priceCents: centsOf(price) ?? 0,
  official: !!fromShop && d.photos[0] === fromShop, details: detailsOf(rows),
})

function fieldsOf({ usage: _, ...fields }: Piece): Fields { return fields }

export function Form({ closet, piece }: { closet: Closet; piece?: Piece }) {
  // The closet may be read again while the form is open: what the person
  // changed is told from the piece they opened.
  const [before] = useState(() => (piece ? fieldsOf(piece) : blank))
  const [draft, setDraft] = useState(() => draftOf(before))
  const [errors, setErrors] = useState<Errors>({})
  const [open, setOpen] = useState<'type' | 'brand' | 'colors' | null>(null)
  const [more, setMore] = useState(false)
  const [sending, setSending] = useState(0)
  const [busy, setBusy] = useState(false)
  const [created, setCreated] = useState<{ brands: string[]; colors: string[] }>({ brands: [], colors: [] })
  const form = useRef<HTMLFormElement>(null)
  const leaving = useRef(false)

  const set = (some: Partial<Draft>) => setDraft(d => ({ ...d, ...some }))
  const flip = (field: 'colors' | 'weathers' | 'occasions') => (name: string) => setDraft(d => ({ ...d, [field]: toggle(d[field], name) }))
  const warm = (by: number) => setDraft(d => ({ ...d, warmth: Math.min(maxWarmth, Math.max(0, d.warmth + by)) }))
  const after = useMemo(() => pieceOf(draft), [draft])
  const changed = Object.keys(changes(before, after)).length > 0 || centsOf(draft.price) === null
  const home = `/${closet.slug}/`
  const back = useBack(piece ? `${home}pieces/${piece.id}` : home)
  const navigate = useNavigate(), opened = useLocation().key !== 'default'
  const blocker = useBlocker(() => (changed || sending > 0) && !leaving.current)
  useEffect(() => {
    if (blocker.state !== 'blocked') return
    if (confirm('Sair sem salvar as mudanças?')) blocker.proceed()
    else blocker.reset()
  }, [blocker])

  useEffect(() => {
    const warn = (e: BeforeUnloadEvent) => { if ((changed || sending > 0) && !leaving.current) e.preventDefault() }
    addEventListener('beforeunload', warn)
    return () => removeEventListener('beforeunload', warn)
  }, [changed, sending])

  const group = closet.groups.find(g => g.types.includes(draft.type))
  const warms = group?.tab === 'Roupas' || draft.warmth > 0 || draft.layer > 0

  async function addPhotos(files: File[]) {
    const room = maxPhotos - draft.photos.length - sending
    const chosen = files.slice(0, Math.max(0, room))
    setErrors(e => ({ ...e, photos: files.length > room ? `O limite é ${maxPhotos} fotos por peça.` : undefined }))
    setSending(n => n + chosen.length)
    for (const file of chosen) {
      try {
        const { id } = await sendPhoto(closet.slug, file)
        setDraft(d => ({ ...d, photos: [...d.photos, id] }))
      } catch (e) {
        setErrors(now => ({ ...now, photos: messageOf(e) }))
      } finally {
        setSending(n => n - 1)
      }
    }
  }

  function check(): Errors {
    const found: Errors = {}
    if (!piece && !draft.photos.length) found.photos = 'Falta uma foto.'
    if (!after.name) found.name = 'Falta o nome.'
    if (!after.type && (!piece || piece.type)) found.type = 'Falta o tipo.'
    if (centsOf(draft.price) === null) found.price = 'Escreva só o valor, como 49,90.'
    return found
  }

  async function save(e: FormEvent) {
    e.preventDefault()
    if (busy || sending) return
    const found = check()
    setErrors(found)
    const first = Object.keys(found)[0]
    if (first) {
      form.current?.querySelector<HTMLElement>(`[data-field=${first}]`)?.focus()
      return
    }
    const fields = changes(before, after)
    if (!Object.keys(fields).length) { back(); return }
    setBusy(true)
    try {
      for (const name of created.brands.filter(n => n === after.brand)) {
        await createCategory(closet.slug, 'brand', name)
        setCreated(c => ({ ...c, brands: c.brands.filter(n => n !== name) }))
      }
      for (const name of created.colors.filter(n => after.colors.includes(n))) {
        await createCategory(closet.slug, 'color', name)
        setCreated(c => ({ ...c, colors: c.colors.filter(n => n !== name) }))
      }
      const saved = await savePiece(closet.slug, before.id, fields)
      await leave(saved, piece ? 'Mudanças salvas' : 'Peça salva')
    } catch (e) {
      setErrors({ form: messageOf(e) })
      setBusy(false)
    }
  }

  async function leave(saved: Saved, text: string) {
    leaving.current = true
    showNext({ text, undo: { slug: closet.slug, change: saved.change } })
    if (saved.removed) {
      await navigate(home, { replace: true })
      await afterChange(closet.slug)
      return
    }
    await afterChange(closet.slug)
    if (piece && opened) await navigate(-1)
    else await navigate(`${home}pieces/${saved.piece}`, { replace: true })
  }

  async function remove() {
    if (busy) return
    setBusy(true)
    try {
      const saved = await removePiece(closet.slug, before.id)
      await leave(saved, 'Peça removida')
    } catch (e) {
      setErrors({ form: messageOf(e) })
      setBusy(false)
    }
  }


  const brands = [...created.brands, ...closet.brands.toSorted(compareNames)]
  const [known] = useState(() => ({
    colors: byUse(closet.pieces.flatMap(p => p.colors), closet.colors),
    occasions: byUse(closet.pieces.flatMap(p => p.occasions), closet.occasions),
  }))
  const colors = [...created.colors, ...known.colors]
  const text = (field: 'name' | 'price' | 'link' | 'linkText' | 'doubt', label: string, props = {}) => (
    <Field label={label} error={field === 'name' || field === 'price' ? errors[field] : undefined}>
      <input data-field={field} value={draft[field]} maxLength={field === 'link' ? 2000 : 200} autoComplete="off"
        aria-invalid={!!errors[field as 'name']} onChange={e => set({ [field]: e.target.value })} {...props} />
    </Field>
  )

  return (
    <form className="e-form" ref={form} onSubmit={save} noValidate>
      <header className="e-top">
        <button type="button" className="e-x" aria-label="Fechar sem salvar" onClick={back}><Icon name="close" size={24} /></button>
        <h1>{piece ? 'Editar peça' : 'Nova peça'}</h1>{piece && <small>Nº {piece.id}</small>}
      </header>
      <Photos slug={closet.slug} photos={draft.photos} fromShop={draft.fromShop} sending={sending} error={errors.photos}
        onChange={photos => set({ photos })} onShop={fromShop => set({ fromShop })} onFiles={addPhotos} />
      <div className="e-fields">
        {text('name', 'Nome')}
        <div className="e-two">
          <Select label="Tipo" field="type" value={draft.type} error={errors.type} onOpen={() => setOpen('type')} />
          <Select label="Marca" field="brand" value={draft.brand} onOpen={() => setOpen('brand')} />
        </div>
        <Chips label="Cores" names={firstOf(colors, draft.colors, 6)} chosen={draft.colors} withSwatch onToggle={flip('colors')}>
          <button type="button" className="e-link" onClick={() => setOpen('colors')}>Ver todas</button>
        </Chips>
        <Chips label="Temperatura" names={byHeat(closet.weathers)} chosen={draft.weathers} onToggle={flip('weathers')} />
        <Chips label="Ocasião" names={known.occasions} chosen={draft.occasions} onToggle={flip('occasions')} />
        {warms && <div className="e-two">
          <div className="e-field" role="group" aria-label="Quanto esquenta">
            <span className="e-label">Esquenta quanto a mais que uma camiseta</span>
            <div className="e-step">
              <button type="button" aria-label="Menos" disabled={draft.warmth <= 0} onClick={() => warm(-1)}>−</button>
              <output>{draft.warmth ? `${draft.warmth} °C` : 'Não sei'}</output>
              <button type="button" aria-label="Mais" disabled={draft.warmth >= maxWarmth} onClick={() => warm(1)}>+</button>
            </div>
            {draft.warmth > 0 && closet.tshirt > 0 && <small>Só com camiseta, serve até {closet.tshirt - draft.warmth} °C</small>}
          </div>
          <Chips label="Onde vai" names={layers} chosen={draft.layer ? [layers[draft.layer - 1]!] : []}
            onToggle={n => { const layer = layers.indexOf(n) + 1; set({ layer: layer === draft.layer ? 0 : layer }) }} />
        </div>}
        <div className="e-two">
          {text('price', 'Preço em euros', { inputMode: 'decimal', placeholder: '49,90' })}
          {text('link', 'Link da loja', { type: 'url', inputMode: 'url' })}
        </div>
        <button type="button" className="e-link e-more" aria-expanded={more} onClick={() => setMore(!more)}>{more ? 'Menos detalhes' : 'Mais detalhes'}</button>
        {more && <>
          {text('linkText', 'Nome do produto na loja')}
          {text('doubt', 'Algo a confirmar')}
          <div className="e-field" role="group" aria-label="Detalhes da peça">
            <span className="e-label">Detalhes da peça</span>
            {draft.rows.map(row => {
              const change = (some: Partial<Row>) => set({ rows: draft.rows.map(r => (r.key === row.key ? { ...r, ...some } : r)) })
              return <div className="e-row" key={row.key}>
                <input value={row.label} maxLength={200} placeholder="Material" aria-label="Detalhe" onChange={e => change({ label: e.target.value })} />
                <input value={row.value} maxLength={200} placeholder="100% algodão" aria-label={`Valor de ${row.label || 'detalhe'}`} onChange={e => change({ value: e.target.value })} />
                <button type="button" className="e-x" aria-label={`Tirar ${row.label || 'detalhe'}`} onClick={() => set({ rows: draft.rows.filter(r => r.key !== row.key) })}><Icon name="close" size={18} /></button>
              </div>
            })}
            {draft.rows.length < 20 && <button type="button" className="e-link" onClick={() => set({ rows: [...draft.rows, { key: Math.max(-1, ...draft.rows.map(r => r.key)) + 1, label: '', value: '' }] })}>Adicionar detalhe</button>}
          </div>
        </>}
        {piece && <button type="button" className="e-remove" disabled={busy} onClick={remove}>Remover do closet</button>}
      </div>
      <footer className="e-foot">
        {errors.form && <p className="e-error" role="alert">{errors.form}</p>}
        <button className="e-btn" disabled={busy || sending > 0}>{busy ? 'Salvando…' : sending ? 'Enviando fotos…' : piece ? 'Salvar mudanças' : 'Salvar peça'}</button>
        <button type="button" className="e-btn e-ghost" onClick={back}>Cancelar</button>
        {!piece && <small>Só foto, nome e tipo são obrigatórios. O resto pode ficar para depois.</small>}
      </footer>

      {open === 'type' && <Picker title="Tipo" sections={closet.groups.map(g => ({ title: g.name, names: g.types }))} chosen={draft.type ? [draft.type] : []}
        onToggle={type => set({ type })} onClose={() => setOpen(null)} />}
      {open === 'brand' && <Picker title="Marca" sections={[{ names: brands }]} chosen={draft.brand ? [draft.brand] : []} none="Sem marca"
        onToggle={brand => set({ brand })} onClose={() => setOpen(null)}
        onCreate={name => { setCreated(c => ({ ...c, brands: [name, ...c.brands] })); set({ brand: name }) }} />}
      {open === 'colors' && <Picker title="Cores" many colors sections={[{ names: colors }]} chosen={draft.colors}
        onToggle={flip('colors')} onClose={() => setOpen(null)}
        onCreate={typed => {
          const name = typed.charAt(0).toUpperCase() + typed.slice(1)
          setCreated(c => ({ ...c, colors: [name, ...c.colors] }))
          flip('colors')(name)
        }} />}
    </form>
  )
}

function Field({ label, error, children }: { label: string; error?: string; children: ReactNode }) {
  return <label className={'e-field' + (error ? ' e-bad' : '')}><span className="e-label">{label}</span>{children}{error && <span className="e-error">{error}</span>}</label>
}

function Select({ label, field, value, error, onOpen }: { label: string; field: string; value: string; error?: string; onOpen: () => void }) {
  return <div className={'e-field' + (error ? ' e-bad' : '')}><span className="e-label" id={`e-${field}`}>{label}</span>
    <button type="button" className="e-select" data-field={field} aria-labelledby={`e-${field} e-${field}-now`} onClick={onOpen}>
      <span id={`e-${field}-now`}>{value || 'Escolher'}</span><Icon name="down" size={20} /></button>
    {error && <span className="e-error">{error}</span>}</div>
}

function Chips({ label, names, chosen, withSwatch, onToggle, children }: {
  label: string; names: string[]; chosen: string[]; withSwatch?: boolean; onToggle: (name: string) => void; children?: ReactNode
}) {
  return <div className="e-field" role="group" aria-label={label}><span className="e-label">{label}</span>
    <div className="e-chips">
      {names.map(n => <button type="button" key={n} className="e-chip" aria-pressed={chosen.includes(n)} onClick={() => onToggle(n)}>
        {withSwatch && swatch(n) && <i style={{ background: swatch(n) }} />}{n}</button>)}
      {children}
    </div></div>
}
