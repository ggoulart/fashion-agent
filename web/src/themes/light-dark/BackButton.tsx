import { Icon } from '../../components/Icon.tsx'
import { useBack } from '../../hooks/useBack.ts'

export function BackButton({ to }: { to: string }) {
  const back = useBack(to)
  return <button type="button" className="back" aria-label="Voltar" onClick={back}><Icon name="arrow" size={24} /></button>
}
