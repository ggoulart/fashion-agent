import { Navigate, useParams, useSearchParams } from 'react-router'
import { useAccount } from '../api/store.ts'
import { useSite } from '../components/site.ts'
import { browse } from '../model/browse.ts'
import { useViews } from '../themes/views.ts'
import { Form } from './form/Form.tsx'
import { Loading, NoCloset, NotFound } from './Problems.tsx'
import { Failed } from './Site.tsx'

const Title = ({ children }: { children: string }) => <title>{`${children} · Fashion Agent`}</title>

export function Start() {
  const { data, error } = useAccount()
  if (error) return <Failed error={error} />
  if (!data) return <Loading />
  return data.own ? <Navigate to={`/${data.own}/`} replace /> : <NoCloset account={data} />
}

export function ClosetPage() {
  const { closet } = useSite(), { ClosetView } = useViews()
  const [query] = useSearchParams()
  return <><Title>{closet.name}</Title><ClosetView browsing={browse(closet, query)} /></>
}

function usePiece() {
  const id = useParams().id
  return useSite().closet.pieces.find(p => String(p.id) === id)
}

export function PiecePage() {
  const piece = usePiece(), { PieceView } = useViews()
  return piece ? <><Title>{piece.name}</Title><PieceView key={piece.id} piece={piece} /></> : <NotFound />
}

export function LookPage() {
  const id = useParams().id, { LookView } = useViews()
  const look = useSite().closet.looks.find(l => String(l.id) === id)
  return look ? <><Title>{look.name}</Title><LookView look={look} /></> : <NotFound />
}

export function NewPage() {
  const { closet } = useSite(), { FormView } = useViews()
  return closet.own ? <><Title>Nova peça</Title><FormView><Form closet={closet} /></FormView></> : <NotFound />
}

export function EditPage() {
  const { closet } = useSite(), { FormView } = useViews(), piece = usePiece()
  return closet.own && piece ? <><Title>Editar peça</Title><FormView><Form key={piece.id} closet={closet} piece={piece} /></FormView></> : <NotFound />
}
