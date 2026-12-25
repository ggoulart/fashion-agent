import { Link } from 'react-router'
import { useBack } from '../../hooks/useBack.ts'

export function TopBar({ title, to, edit }: { title: string; to: string; edit?: boolean }) {
  const back = useBack(to)
  return <header className="top"><button type="button" onClick={back}>‹ voltar</button><b>{title}</b>{edit && <Link className="e-change" to="edit">editar</Link>}</header>
}
