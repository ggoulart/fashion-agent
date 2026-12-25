import { useLocation, useNavigate } from 'react-router'

// useBack returns to the page before, or to the address if this one was
// opened directly.
export function useBack(otherwise: string) {
  const navigate = useNavigate(), first = useLocation().key === 'default'
  return () => { void (first ? navigate(otherwise, { replace: true }) : navigate(-1)) }
}
