import { type MouseEvent, type RefObject, useCallback, useEffect } from 'react'
import { Link, useLocation } from 'react-router'
import { closetURL, looksTab, tabsOf, type View, views } from '../domain/browse.ts'
import { plural, sameName } from '../domain/names.ts'
import { useSite } from '../hooks/useSite.ts'
import { chooseTheme, themes, useTheme } from '../hooks/useTheme.ts'
import { Icon } from './Icon.tsx'

const viewIcons: Record<View, string> = {
  new: 'M11 2q1 8 9 9q-8 1-9 9q-1-8-9-9q8-1 9-9z',
  check: 'M4 3h14v16H4zM8 11l2.5 2.5L15 8.5',
}

// Menu lives outside the pages, so that it can slide away over the next one.
export function Menu({ dialog }: { dialog: RefObject<HTMLDialogElement | null> }) {
  const { account, closet } = useSite()
  const theme = useTheme(), here = useLocation()
  const close = useCallback(async () => {
    const menu = dialog.current
    if (!menu?.open || menu.classList.contains('closing')) return
    menu.classList.add('closing')
    await Promise.allSettled(menu.getAnimations().map(a => a.finished))
    menu.classList.remove('closing')
    menu.close()
  }, [dialog])
  useEffect(() => { void close() }, [here, close])

  const query = new URLSearchParams(here.search)
  const onList = here.pathname === `/${closet.slug}/` || here.pathname === `/${closet.slug}`
  const view = query.get('view') ?? '', tab = query.get('tab') ?? ''
  const current = (yes: boolean) => (onList && yes ? ('page' as const) : undefined)
  const seen = account.closets.toSorted((a, b) => Number(b.slug === account.own) - Number(a.slug === account.own))
  const shown = (['new', 'check'] as const).filter(v => (v === 'check' ? closet.pieces.some(p => p.doubt) : closet.pieces.length > 0))
  const outside = (e: MouseEvent) => {
    if (e.target === dialog.current && e.clientX > dialog.current.getBoundingClientRect().right) void close()
  }

  return (
    <dialog id="menu" aria-label="Menu" ref={dialog} onClick={outside} onCancel={e => { e.preventDefault(); void close() }}>
      <header><span className="mono" aria-hidden="true">{[...account.name][0]?.toUpperCase()}</span>
        <p><b>{account.name}</b>{account.family && <small>Família {account.family}</small>}</p>
        <button type="button" aria-label="Fechar" onClick={close}>×</button></header>
      {seen.length > 1 && <ul className={'switch' + (seen.length > 2 ? ' many' : '')} aria-label="Closets">
        {seen.map(c => <li key={c.slug}><Link to={closetURL(c.slug)} aria-current={c.slug === closet.slug || undefined} onClick={close}>
          {c.slug === account.own ? 'Meu closet' : c.name}<small>{c.pieces ? plural(c.pieces, 'peça', 'peças') : 'vazio'}</small></Link></li>)}
      </ul>}
      <ul className="sections" aria-label="Seções">
        <li><Link to={closetURL(closet.slug)} aria-current={current(!view && !tab)} onClick={close}>Tudo</Link></li>
        {[...tabsOf(closet), looksTab].map(t => <li key={t}>
          <Link to={closetURL(closet.slug, { tab: t })} aria-current={current(!view && sameName(t, tab))} onClick={close}>{t}</Link></li>)}
      </ul>
      {(closet.own || shown.length > 0) && <ul className="views">
        {closet.own && <li><Link to={`/${closet.slug}/pieces/new`} onClick={close}><Icon name="plus" />Adicionar peça</Link></li>}
        {shown.map(v => <li key={v}>
          <Link to={closetURL(closet.slug, { view: v })} aria-current={current(view === v)} onClick={close}>
            <svg viewBox="0 0 22 22" aria-hidden="true"><path d={viewIcons[v]} /></svg>{views[v]}</Link></li>)}
      </ul>}
      <div className="themes" role="group" aria-label="Tema"><p>Tema</p><div>
        {themes.map(t => <button type="button" key={t.id} aria-pressed={t.id === theme} onClick={() => chooseTheme(t.id)}><i className={t.id} />{t.name}</button>)}
      </div></div>
      <a className="leave" href="/cdn-cgi/access/logout"><svg viewBox="0 0 22 22" aria-hidden="true"><path d="M9 3H4v16h5M9 11h10M15 7l4 4-4 4" /></svg>Sair da conta</a>
    </dialog>
  )
}
