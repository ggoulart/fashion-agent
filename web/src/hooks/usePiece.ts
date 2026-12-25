import { useParams } from 'react-router'
import { useSite } from './useSite.ts'

export function usePiece() {
  const id = useParams().id
  return useSite().closet.pieces.find(p => String(p.id) === id)
}
