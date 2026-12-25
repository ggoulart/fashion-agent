import { Title } from '../components/Title.tsx'
import { usePiece } from '../hooks/usePiece.ts'
import { useViews } from '../themes/useViews.ts'
import { NotFoundPage } from './NotFoundPage.tsx'

export function PiecePage() {
  const piece = usePiece(), { PieceView } = useViews()
  return piece ? <><Title>{piece.name}</Title><PieceView key={piece.id} piece={piece} /></> : <NotFoundPage />
}
