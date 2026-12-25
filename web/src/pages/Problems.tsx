import { useEffect, useState } from 'react'
import { Link } from 'react-router'
import { useViews } from '../themes/views.ts'
import type { Account } from '../model/types.ts'

export function NotFound() {
  const { MessageView } = useViews()
  return <MessageView title="Não encontrada" action={<Link to="/">Voltar</Link>}>Essa página ou peça não existe, ou foi removida.</MessageView>
}

export function NoCloset({ account }: { account: Account }) {
  const { MessageView } = useViews()
  return <MessageView title="Sem closet">Você entrou como {account.email}, mas esta conta ainda não tem um closet.</MessageView>
}

export function Problem({ message }: { message: string }) {
  const { MessageView } = useViews()
  return <MessageView title="Não abriu" action={<button type="button" onClick={() => location.reload()}>Recarregar</button>}>{message}</MessageView>
}

// Loading says nothing at first: most of the time it is gone in an instant.
export function Loading() {
  const [slow, setSlow] = useState(false)
  useEffect(() => { const t = setTimeout(() => setSlow(true), 600); return () => clearTimeout(t) }, [])
  return <p className="loading" role="status">{slow && 'Abrindo o closet…'}</p>
}
