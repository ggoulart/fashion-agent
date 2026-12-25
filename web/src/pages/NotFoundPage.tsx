import { Link } from 'react-router'
import { useViews } from '../themes/useViews.ts'

export function NotFoundPage() {
  const { MessageView } = useViews()
  return <MessageView title="Não encontrada" action={<Link to="/">Voltar</Link>}>Essa página ou peça não existe, ou foi removida.</MessageView>
}
