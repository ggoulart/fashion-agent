import { byUse, compareNames, fold, sameName } from './names.ts'
import type { Closet, Group, Piece } from './types.ts'

export const looksTab = 'Looks'
export const views = { new: 'Novidades', check: 'Para conferir' } as const
export type View = keyof typeof views

const noBrand = 'Sem marca'
const others: Group = { name: 'Outros', tab: '', types: [] }

export type Dimension = { key: string; label: string; options: { value: string; checked: boolean }[]; chosen: number }

export type Browsing = {
  view: View | ''; tab: string; group: string; text: string
  tabs: string[]; groups: string[]
  dimensions: Dimension[]
  chosen: { key: string; value: string }[]
  found: Piece[]
  // plain means that nothing narrows the list, apart from the tab.
  plain: boolean
}

const dimensions: { key: string; label: string; values: (p: Piece) => string[] }[] = [
  { key: 'type', label: 'Categoria', values: p => (p.type ? [p.type] : []) },
  { key: 'color', label: 'Cor', values: p => p.colors },
  { key: 'weather', label: 'Temperatura', values: p => p.weathers },
  { key: 'occasion', label: 'Ocasião', values: p => p.occasions },
  { key: 'brand', label: 'Marca', values: p => [p.brand || noBrand] },
]

export const isFilter = (key: string) => dimensions.some(d => d.key === key)

export function groupOf(closet: Closet): (p: Piece) => Group {
  const byType = new Map(closet.groups.flatMap(g => g.types.map(t => [t, g] as const)))
  return p => byType.get(p.type) ?? others
}

export const groupsWithOthers = (closet: Closet) => [...closet.groups, others]

export function tabsOf(closet: Closet): string[] {
  const group = groupOf(closet)
  const used = new Set(closet.pieces.map(p => group(p).tab))
  return [...new Set(closet.groups.map(g => g.tab))].filter(t => used.has(t))
}

export function matches(p: Piece, text: string): boolean {
  const all = [p.name, p.type, ...p.colors, ...p.weathers, ...p.occasions, p.brand, p.doubt, p.linkText, ...Object.entries(p.details).flat()]
  const folded = all.map(fold).join(' ')
  return fold(text).split(' ').every(word => folded.includes(word))
}

export function browse(closet: Closet, query: URLSearchParams): Browsing {
  const group = groupOf(closet)
  const asked = (key: string) => query.get(key) ?? ''
  const view = asked('view') in views ? (asked('view') as View) : ''
  const tabs = tabsOf(closet)
  const tab = view ? '' : [...tabs, looksTab].find(t => sameName(t, asked('tab'))) ?? ''
  const text = asked('search').trim()

  let base = closet.pieces.filter(p => !tab || group(p).tab === tab)
  const groups = tab ? closet.groups.filter(g => g.tab === tab && base.some(p => group(p) === g)).map(g => g.name) : []
  if (view === 'check') base = base.filter(p => p.doubt)
  const named = !view && base.some(p => group(p).name === asked('group')) ? asked('group') : ''
  if (named) base = base.filter(p => group(p).name === named)

  const number = /^#?\d+$/.test(text) ? Number(text.replace('#', '')) : 0
  let found = base.filter(p => (number ? p.id === number : matches(p, text)))
  const shown: Dimension[] = [], chosen: Browsing['chosen'] = []
  for (const { key, label, values } of dimensions) {
    const wanted = query.getAll(key)
    const options = byUse(base.flatMap(values)).map(value => ({ value, checked: wanted.includes(value) }))
    const checked = options.filter(o => o.checked).map(o => o.value)
    chosen.push(...checked.map(value => ({ key, value })))
    if (options.length > 1 || checked.length) shown.push({ key, label, options, chosen: checked.length })
    if (checked.length) found = found.filter(p => values(p).some(v => checked.includes(v)))
  }
  return { view, tab, group: named, text, tabs, groups, dimensions: shown, chosen, found, plain: !view && !named && !text && !chosen.length }
}

const shopPhotoFirst = (a: Piece, b: Piece) => Number(b.official) - Number(a.official) || a.id - b.id
export const newestFirst = (a: Piece, b: Piece) => b.id - a.id

// ordered follows the order of the groups inside a tab, except for the news.
export function ordered(closet: Closet, b: Browsing, byGroup: boolean): Piece[] {
  if (b.view === 'new') return b.found.toSorted(newestFirst)
  const group = groupOf(closet)
  const place = (p: Piece) => (byGroup && b.tab ? closet.groups.indexOf(group(p)) : 0)
  return b.found.toSorted((x, y) => place(x) - place(y) || shopPhotoFirst(x, y))
}

export type Shelf = { name: string; tab: string; photo: string; pieces: number }

export function shelves(closet: Closet): Shelf[] {
  const group = groupOf(closet), recent = closet.pieces.toSorted(newestFirst)
  return groupsWithOthers(closet).flatMap(g => {
    const pieces = recent.filter(p => group(p) === g)
    const pictured = pieces.filter(p => p.photos.length)
    const best = pictured.find(p => p.official) ?? pictured[0]
    return pieces.length ? [{ name: g.name, tab: g.tab, photo: best?.photos[0] ?? '', pieces: pieces.length }] : []
  })
}

export function occasionsOf(closet: Closet): string[] {
  return [...new Set(closet.looks.flatMap(l => l.occasions))].sort(compareNames)
}

type Params = { tab?: string; group?: string; view?: string; occasion?: string; brand?: string }

export function closetURL(slug: string, params: Params = {}): string {
  const query = new URLSearchParams(Object.entries(params).filter(([, v]) => v)).toString()
  return `/${slug}/${query && '?' + query}`
}
