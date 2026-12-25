export type Piece = {
  id: number; name: string; type: string; brand: string; doubt: string; link: string; linkText: string
  priceCents: number; layer: number; warmth: number; official: boolean
  colors: string[]; weathers: string[]; occasions: string[]; photos: string[]
  details: Record<string, string>
}

export type Group = { name: string; tab: string; types: string[] }

export type FormData = {
  closet: string; tshirt: number; piece: Piece | null
  groups: Group[]; brands: string[]; colors: string[]; weathers: string[]; occasions: string[]
}

export type Row = { key: number; label: string; value: string }

export const maxPhotos = 10
export const maxWarmth = 30

export const blank: Piece = {
  id: 0, name: '', type: '', brand: '', doubt: '', link: '', linkText: '', priceCents: 0, layer: 0, warmth: 0,
  official: false, colors: [], weathers: [], occasions: [], photos: [], details: {},
}

export const fold = (s: string) =>
  s.normalize('NFD').replace(/\p{M}/gu, '').toLowerCase().replace(/-/g, ' ').trim().replace(/\s+/g, ' ')

const same = (a: unknown, b: unknown) => JSON.stringify(a) === JSON.stringify(b)

// Only what the person changed is sent, so the form never overwrites what
// Claude changed in the meantime.
export function changes(before: Piece, after: Piece): Partial<Piece> {
  const out: Record<string, unknown> = {}
  for (const key of Object.keys(blank) as (keyof Piece)[]) {
    if (key === 'id' || key === 'details') continue
    if (!same(before[key], after[key])) out[key] = after[key]
  }
  // The server takes a new cover as a photo of the person unless told otherwise.
  if (out.photos) out.official = after.official
  const details = detailChanges(before.details, after.details)
  if (Object.keys(details).length) out.details = details
  return out
}

function detailChanges(before: Record<string, string>, after: Record<string, string>) {
  const out: Record<string, string> = {}
  const kept = new Set(Object.keys(after).map(fold))
  for (const label of Object.keys(before)) if (!kept.has(fold(label))) out[label] = ''
  for (const [label, value] of Object.entries(after)) if (before[label] !== value) out[label] = value
  return out
}

export function detailsOf(rows: Row[]): Record<string, string> {
  return Object.fromEntries(rows.map(r => [r.label.trim(), r.value.trim()]).filter(([label, value]) => label && value))
}

// centsOf reads a price as people type it in Brazil or in Germany; null if it is not one.
export function centsOf(text: string): number | null {
  let s = text.replace(/[€\s]/g, '')
  if (!s) return 0
  if (s.includes(',')) s = s.replace(/\.(?=\d{3}(\D|$))/g, '').replace(',', '.')
  else if (/^\d{1,3}(\.\d{3})+$/.test(s)) s = s.replaceAll('.', '')
  return /^\d+(\.\d{1,2})?$/.test(s) ? Math.round(Number(s) * 100) : null
}

export const priceText = (cents: number) => (cents ? (cents / 100).toFixed(2).replace('.', ',') : '')

export function fullLink(text: string): string {
  const s = text.trim()
  return s && !/^https?:\/\//i.test(s) ? 'https://' + s : s
}

export const toggle = (list: string[], name: string) =>
  list.includes(name) ? list.filter(n => n !== name) : [...list, name]

// firstOf shows a few choices, always with the ones already made.
export function firstOf(all: string[], chosen: string[], count: number): string[] {
  const shown = all.slice(0, count)
  return [...chosen.filter(n => !shown.includes(n)), ...shown]
}
