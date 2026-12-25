import { worn } from '../../domain/lookFacts.ts'
import type { Look } from '../../domain/types.ts'
import { useSite } from '../../hooks/useSite.ts'
import { Tile } from './Tile.tsx'

export function Cover({ look }: { look: Look }) {
  const pieces = worn(useSite().closet, look).slice(0, 4)
  return <span className="frame"><span className={`cover of${pieces.length}`}>{pieces.map(p => <Tile key={p.id} piece={p} />)}</span></span>
}
