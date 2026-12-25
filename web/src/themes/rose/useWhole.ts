import { groupOf } from '../../domain/browse.ts'
import type { Piece } from '../../domain/types.ts'
import { useSite } from '../../hooks/useSite.ts'

// useWhole tells the photos that must not be cropped: all but those of clothes.
export function useWhole() {
  const group = groupOf(useSite().closet)
  return (p: Piece) => (group(p).tab === 'Roupas' ? '' : ' whole')
}
