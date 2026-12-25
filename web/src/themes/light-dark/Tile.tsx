import { photoURL } from '../../api/client.ts'
import { useSite } from '../../hooks/useSite.ts'

export function Tile({ photo }: { photo?: string }) {
  const { closet } = useSite()
  return <span className="tile">{photo ? <img src={photoURL(closet.slug, photo)} alt="" loading="lazy" /> : <i>sem foto</i>}</span>
}
