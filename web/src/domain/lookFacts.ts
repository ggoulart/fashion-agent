import { groupOf } from './browse.ts'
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

// newestLooks leaves the ones with missing pieces for last.
export const newestLooks = (closet: Closet) =>
  closet.looks.filter(l => worn(closet, l).length).toSorted((a, b) => Number(a.missing > 0) - Number(b.missing > 0) || b.id - a.id)

const headToToe = [
  ['Bonés e gorros'], ['Óculos', 'Brinco'], ['Cachecol', 'Colar'], ['Casacos', 'Blusas e camisas', 'Camisas de time', 'Vestidos'],
  ['Relógios', 'Pulseira', 'Anel', 'Luva'], ['Cinto'], ['Bolsas'], ['Calças', 'Saias e shorts'], ['Meias'],
  ['Tênis', 'Botas', 'Sapatos e saltos', 'Sandálias e chinelos'],
]
const mostNotable = [['Bolsas'], ['Bonés e gorros'], ['Cachecol'], ['Relógios'], ['Óculos'], ['Colar'], ['Cinto'], ['Brinco'], ['Luva'], ['Pulseira'], ['Anel']]
const accessoryRoom = 4

const ranking = (closet: Closet) => {
  const group = groupOf(closet)
  return (order: string[][], p: Piece) => {
    const at = order.findIndex(names => names.includes(p.type) || names.includes(group(p).name))
    return at < 0 ? order.length : at
  }
}

export function fromHeadToToe(closet: Closet, l: Look) {
  const group = groupOf(closet), rank = ranking(closet)
  const pieces = worn(closet, l).toSorted((a, b) => rank(headToToe, a) - rank(headToToe, b) || b.layer - a.layer)
  const accessory = (p: Piece) => group(p).tab === 'Acessórios'
  const main = pieces.find(p => group(p).tab === 'Roupas') ?? pieces.find(p => !accessory(p)) ?? pieces[0]
  return { main, clothes: pieces.filter(p => !accessory(p)), accessories: pieces.filter(accessory) }
}

export function byWeight(closet: Closet, l: Look) {
  const { main, clothes, accessories } = fromHeadToToe(closet, l), rank = ranking(closet)
  const others = clothes.filter(p => p !== main), minor = accessories.filter(p => p !== main)
  const medium = others.length > 4 ? [...others.slice(0, 3), ...others.slice(-1)] : others
  const fits = medium.length === others.length && minor.length <= accessoryRoom
  const kept = minor.toSorted((a, b) => rank(mostNotable, a) - rank(mostNotable, b)).slice(0, accessoryRoom - 1)
  const small = fits ? minor : minor.filter(p => kept.includes(p))
  return { main, medium, small, hidden: others.length + minor.length - medium.length - small.length }
}
