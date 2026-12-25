import { Navigate } from 'react-router'
import { useAccount } from '../api/store.ts'
import { LoadingPage } from './LoadingPage.tsx'
import { NoClosetPage } from './NoClosetPage.tsx'
import { RefusedPage } from './RefusedPage.tsx'

export function StartPage() {
  const { data, error } = useAccount()
  if (error) return <RefusedPage error={error} />
  if (!data) return <LoadingPage />
  return data.own ? <Navigate to={`/${data.own}/`} replace /> : <NoClosetPage account={data} />
}
