import { useViews } from '../themes/useViews.ts'

export function ProblemPage({ message }: { message: string }) {
  const { MessageView } = useViews()
  return <MessageView title="Não abriu" action={<button type="button" onClick={() => location.reload()}>Recarregar</button>}>{message}</MessageView>
}
