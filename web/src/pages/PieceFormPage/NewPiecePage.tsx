import { Title } from '../../components/Title.tsx'
import { useSite } from '../../hooks/useSite.ts'
import { useViews } from '../../themes/useViews.ts'
import { NotFoundPage } from '../NotFoundPage.tsx'
import { PieceForm } from './PieceForm.tsx'

export function NewPiecePage() {
  const { closet } = useSite(), { FormView } = useViews()
  return closet.own ? <><Title>Nova peça</Title><FormView><PieceForm closet={closet} /></FormView></> : <NotFoundPage />
}
