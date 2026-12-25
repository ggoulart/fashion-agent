import { useSearchParams } from 'react-router'
import { isFilter } from '../domain/browse.ts'

// useSearch changes the filters in the address, so that a filtered list can be
// reloaded and shared, without filling the history.
export function useSearch() {
  const [query, setQuery] = useSearchParams()
  const change = (edit: (q: URLSearchParams) => void) => {
    const next = new URLSearchParams(query)
    edit(next)
    setQuery(next, { replace: true, preventScrollReset: true })
  }
  return {
    toggle: (key: string, value: string) => change(q => {
      const now = q.getAll(key)
      q.delete(key)
      for (const v of now.includes(value) ? now.filter(n => n !== value) : [...now, value]) q.append(key, v)
    }),
    search: (text: string) => change(q => { if (text) q.set('search', text); else q.delete('search') }),
    clear: () => change(q => { for (const key of [...q.keys()]) if (isFilter(key) || key === 'search') q.delete(key) }),
  }
}
