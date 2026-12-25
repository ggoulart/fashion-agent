import { compareNames, plural } from './names.ts'
import { priceText } from './money.ts'
import type { Closet, Look, Piece, Usage } from './types.ts'

export type Fact = { label: string; value: string }

export const layers = ['Na pele', 'No meio', 'Por fora']

export const price = (p: Piece) => (p.priceCents ? `${priceText(p.priceCents)} €` : '')

export const tagsOf = (p: Piece) => [p.type, ...p.colors, ...p.weathers, ...p.occasions, p.brand].filter(Boolean)

export function shopOf(p: Piece): string {
  return URL.canParse(p.link) ? new URL(p.link).hostname.replace(/^www\./, '') : ''
}

export function warmthOf(p: Piece, tshirt: number): Fact[] {
  const out: Fact[] = []
  if (p.layer) out.push({ label: 'Posição', value: layers[p.layer - 1] ?? '' })
  if (p.warmth) out.push({ label: 'Esquenta', value: `${p.warmth} °C` })
  if (p.warmth && tshirt) out.push({ label: 'Só com camiseta', value: `até ${tshirt - p.warmth} °C` })
  return out
}

export function detailsOf(p: Piece): Fact[] {
  const first = (label: string) => Number(label !== 'Material')
  return Object.entries(p.details).map(([label, value]) => ({ label, value }))
    .sort((a, b) => first(a.label) - first(b.label) || compareNames(a.label, b.label))
}

export function usedText(verb: string, { days, last }: Usage): string {
  if (!last) return ''
  const day = last.split('-').reverse().join('/')
  return days === 1 ? `${verb} 1 vez, em ${day}` : `${verb} ${days} vezes, a última em ${day}`
}

export const goodTo = (l: Look) => (l.goodTo === null ? '' : `até ${l.goodTo} °C`)

export function aboutLook(l: Look): string {
  if (l.missing) return l.missing === 1 ? 'falta uma peça' : `faltam ${l.missing} peças`
  return goodTo(l) || l.occasions.join(', ')
}

export function missingText(l: Look): string {
  if (!l.missing) return ''
  const gone = l.missing === 1 ? 'Falta uma peça, que saiu do closet.' : `Faltam ${plural(l.missing, 'peça', 'peças')}, que saíram do closet.`
  return gone + ' Peça ao Claude para trocar.'
}

export const worn = (closet: Closet, l: Look) => l.pieces.flatMap(id => closet.pieces.find(p => p.id === id) ?? [])

export const looksWith = (closet: Closet, p: Piece) => closet.looks.filter(l => l.pieces.includes(p.id))

export const newestWholeLook = (closet: Closet) =>
  closet.looks.filter(l => !l.missing).toSorted((a, b) => b.id - a.id)[0]
