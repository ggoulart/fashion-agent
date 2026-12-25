import { useEffect, useRef, useState } from 'react'
import { useLocation } from 'react-router'
import { AddButton } from '../../components/AddButton.tsx'
import { Icon } from '../../components/Icon.tsx'
import { type Browsing, looksTab } from '../../domain/browse.ts'
import { useSearch } from '../../hooks/useSearch.ts'
import { useSearchText } from '../../hooks/useSearchText.ts'
import { useSite } from '../../hooks/useSite.ts'
import { Bar } from './Bar.tsx'
import { Home } from './Home.tsx'
import { Looks } from './Looks.tsx'
import { Shop } from './Shop.tsx'
import { Tabs } from './Tabs.tsx'

export function ClosetView({ browsing: b }: { browsing: Browsing }) {
  const { closet } = useSite(), { search } = useSearch()
  const field = useRef<HTMLInputElement>(null)
  const asked = useLocation().hash === '#search'
  const [open, setOpen] = useState(asked)
  useEffect(() => { if (open) field.current?.focus() }, [open])
  const text = useSearchText(b.text, search)
  const onLooks = b.tab === looksTab, home = b.plain && !b.tab && closet.pieces.length > 0

  return <>
    <Bar onFind={onLooks ? undefined : () => { setOpen(true); field.current?.focus() }} />
    <main>
      <Tabs current={b.view ? undefined : b.tab} />
      {!onLooks && <form role="search" onSubmit={e => { e.preventDefault(); field.current?.blur() }}>
        <label className={'field' + (open || b.text ? ' shown' : '')}><Icon name="lens" size={24} />
          <input id="search" type="search" ref={field} placeholder="Buscar peça, marca ou nº" aria-label="Buscar" autoComplete="off" {...text} /></label>
      </form>}
      {onLooks ? <Looks /> : home ? <Home /> : <Shop b={b} />}
      {!onLooks && <AddButton />}
    </main>
  </>
}
