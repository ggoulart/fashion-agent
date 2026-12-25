import { plural } from './names.ts'
import type { Closet, Look, Piece } from './types.ts'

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
