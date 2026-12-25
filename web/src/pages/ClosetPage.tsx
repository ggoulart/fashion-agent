import { useSearchParams } from 'react-router'
import { Title } from '../components/Title.tsx'
import { browse } from '../domain/browse.ts'
import { useSite } from '../hooks/useSite.ts'
import { useViews } from '../themes/useViews.ts'

export function ClosetPage() {
  const { closet } = useSite(), { ClosetView } = useViews()
  const [query] = useSearchParams()
  return <><Title>{closet.name}</Title><ClosetView browsing={browse(closet, query)} /></>
}
