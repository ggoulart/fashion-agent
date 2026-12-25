import { Outlet, useParams } from 'react-router'
import { useAccount, useClosetData } from '../api/store.ts'
import { SiteContext } from '../hooks/useSite.ts'
import { LoadingPage } from './LoadingPage.tsx'
import { NoClosetPage } from './NoClosetPage.tsx'
import { RefusedPage } from './RefusedPage.tsx'

export function ClosetLayout() {
  const slug = useParams().closet ?? ''
  const account = useAccount(), closet = useClosetData(slug)
  const error = account.error ?? closet.error
  if (account.data && !account.data.own) return <NoClosetPage account={account.data} />
  if (error) return <RefusedPage error={error} />
  if (!account.data || !closet.data) return <LoadingPage />
  return <SiteContext value={{ account: account.data, closet: closet.data }}><Outlet key={slug} /></SiteContext>
}
