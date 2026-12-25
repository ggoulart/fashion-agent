import type { Group, Piece } from './types.ts'

type Rank = (p: Piece) => number

const lightToDark = [
  'Branco', 'Transparente', 'Prata', 'Bege', 'Cor da pele', 'Nude rosado', 'Amarelo', 'Dourado', 'Rosa', 'Laranja', 'Caramelo', 'Leopardo', 'Vermelho', 'Ferrugem',
  'Cinza', 'Azul', 'Verde', 'Roxo', 'Azul petróleo', 'Marrom', 'Bordô', 'Grafite metalizado', 'Cinza-chumbo', 'Azul escuro', 'Azul-marinho',
  'Preto estampado', 'Preto desbotado', 'Preto',
]
const dressyToSporty = ['Formal', 'Formal casual', 'Dia a dia', 'Esporte']

const orLast = (n: number) => (n < 0 ? Infinity : n)
const color: Rank = p => orLast(lightToDark.indexOf(p.colors[0] ?? ''))
const warmth: Rank = p => p.warmth || Infinity
const nationalTeam: Rank = p => Number(/^sele[cç][aã]o/i.test(p.details['Time'] ?? ''))
const newestSeason: Rank = p => {
  const year = /\b(19|20)\d\d/.exec(`${p.details['Temporada'] ?? ''} ${p.name}`)
  return year ? -Number(year[0]) : Infinity
}
const sportiness: Rank = p => {
  const known = p.occasions.map(o => dressyToSporty.indexOf(o)).filter(n => n >= 0)
  return known.length ? known.reduce((a, b) => a + b, 0) / known.length : Infinity
}

const compare = (a: number, b: number) => (a === b ? 0 : a < b ? -1 : 1)

export const shopPhotoFirst = (a: Piece, b: Piece) => Number(b.official) - Number(a.official) || a.id - b.id

export function insideGroup(g: Group): (a: Piece, b: Piece) => number {
  const type: Rank = p => orLast(g.types.indexOf(p.type))
  const ranks = { 'Camisas de time': [type, nationalTeam, newestSeason], 'Casacos': [warmth, color], 'Relógios': [sportiness, color] }[g.name] ?? [type, color]
  return (a, b) => ranks.reduce((found, rank) => found || compare(rank(a), rank(b)), 0) || shopPhotoFirst(a, b)
}
