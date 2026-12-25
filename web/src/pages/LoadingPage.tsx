import { useEffect, useState } from 'react'

// Loading says nothing at first: most of the time it is gone in an instant.
export function LoadingPage() {
  const [slow, setSlow] = useState(false)
  useEffect(() => { const t = setTimeout(() => setSlow(true), 600); return () => clearTimeout(t) }, [])
  return <p className="loading" role="status">{slow && 'Abrindo o closet…'}</p>
}
