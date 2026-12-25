import type { Account } from '../domain/types.ts'
import { useViews } from '../themes/useViews.ts'

export function NoClosetPage({ account }: { account: Account }) {
  const { MessageView } = useViews()
  return <MessageView title="Sem closet">Você entrou como {account.email}, mas esta conta ainda não tem um closet.</MessageView>
}
