import { Link, useSearchParams } from 'react-router'
import { closetURL, looksTab, occasionsOf } from '../../domain/browse.ts'
import { useSite } from '../../hooks/useSite.ts'
import { LookCard } from './LookCard.tsx'

export function Looks() {
  const { closet } = useSite(), [query] = useSearchParams()
  const occasions = occasionsOf(closet), asked = query.get('occasion') ?? ''
  const occasion = occasions.includes(asked) ? asked : ''
  const looks = closet.looks.filter(l => !occasion || l.occasions.includes(occasion))
  return <>
    {occasions.length > 0 && <p className="pills">{['', ...occasions].map(o =>
      <Link key={o} to={closetURL(closet.slug, { tab: looksTab, occasion: o })} replace preventScrollReset aria-current={o === occasion || undefined}>{o || 'Todos'}</Link>)}</p>}
    {looks.length ? <div className="looks">{looks.map(l => <LookCard key={l.id} look={l} />)}</div>
      : <p className="empty">Nenhum look salvo ainda. Peça ao Claude para montar um com estas peças e, quando gostar, diga “salva esse look”.</p>}
  </>
}
