import { useParams } from 'react-router'
import { Title } from '../components/Title.tsx'
import { useSite } from '../hooks/useSite.ts'
import { useViews } from '../themes/useViews.ts'
import { NotFoundPage } from './NotFoundPage.tsx'

export function LookPage() {
  const id = useParams().id, { LookView } = useViews()
  const look = useSite().closet.looks.find(l => String(l.id) === id)
  return look ? <><Title>{look.name}</Title><LookView look={look} /></> : <NotFoundPage />
}
