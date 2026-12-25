import { Title } from '../../components/Title.tsx'
import { usePiece } from '../../hooks/usePiece.ts'
import { useSite } from '../../hooks/useSite.ts'
import { useViews } from '../../themes/useViews.ts'
import { NotFoundPage } from '../NotFoundPage.tsx'
import { PieceForm } from './PieceForm.tsx'

export function EditPiecePage() {
  const { closet } = useSite(), { FormView } = useViews(), piece = usePiece()
  return closet.own && piece ? <><Title>Editar peça</Title><FormView><PieceForm key={piece.id} closet={closet} piece={piece} /></FormView></> : <NotFoundPage />
}
