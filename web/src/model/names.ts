export const fold = (s: string) =>
  s.normalize('NFD').replace(/\p{M}/gu, '').toLowerCase().replace(/-/g, ' ').trim().replace(/\s+/g, ' ')

const order = (a: string, b: string) => (a < b ? -1 : a > b ? 1 : 0)

export const compareNames = (a: string, b: string) => order(fold(a), fold(b)) || order(a, b)

export const sameName = (a: string, b: string) => fold(a) === fold(b)

export const plural = (n: number, one: string, many: string) => `${n} ${n === 1 ? one : many}`

// byUse puts the names used most first.
export function byUse(used: string[], names = [...new Set(used)]): string[] {
  const uses = new Map<string, number>()
  for (const n of used) uses.set(n, (uses.get(n) ?? 0) + 1)
  return [...names].sort((a, b) => (uses.get(b) ?? 0) - (uses.get(a) ?? 0) || compareNames(a, b))
}
