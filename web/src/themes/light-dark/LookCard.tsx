import { Link } from 'react-router'
import { aboutLook } from '../../domain/lookFacts.ts'
import type { Look } from '../../domain/types.ts'
import { useSite } from '../../hooks/useSite.ts'
import { Cover } from './Cover.tsx'

export function LookCard({ look }: { look: Look }) {
  const { closet } = useSite(), about = aboutLook(look)
  return <Link className="look" to={`/${closet.slug}/looks/${look.id}`}><Cover look={look} /><b>{look.name}</b>{about && <small>{about}</small>}</Link>
}
