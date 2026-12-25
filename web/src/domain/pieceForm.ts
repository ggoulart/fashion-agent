import { fold } from './names.ts'
import type { Piece } from './types.ts'

export type Fields = Omit<Piece, 'usage'>

export type Row = { key: number; label: string; value: string }

export const maxPhotos = 10
export const maxWarmth = 30

export const blank: Fields = {
  id: 0, name: '', type: '', brand: '', doubt: '', link: '', linkText: '', priceCents: 0, layer: 0, warmth: 0,
  official: false, colors: [], weathers: [], occasions: [], photos: [], details: {},
}

const same = (a: unknown, b: unknown) => JSON.stringify(a) === JSON.stringify(b)

// Only what the person changed is sent, so the form never overwrites what
// Claude changed in the meantime.
export function changes(before: Fields, after: Fields): Partial<Fields> {
  const out: Record<string, unknown> = {}
  for (const key of Object.keys(blank) as (keyof Fields)[]) {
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

export function detailsFromRows(rows: Row[]): Record<string, string> {
  return Object.fromEntries(rows.map(r => [r.label.trim(), r.value.trim()]).filter(([label, value]) => label && value))
}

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

const fromHotToCold = ['Calor', 'Meia estação', 'Frio', 'Camada']

export const byHeat = (weathers: string[]) => weathers.toSorted((a, b) => fromHotToCold.indexOf(a) - fromHotToCold.indexOf(b))
