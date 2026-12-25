import { Outlet, ScrollRestoration, useParams } from 'react-router'
import type { Refused } from '../api/client.ts'
import { useAccount, useClosetData } from '../api/store.ts'
import { SiteContext } from '../components/site.ts'
import { Toast } from '../components/toast.tsx'
import { Loading, NoCloset, NotFound, Problem } from './Problems.tsx'

export function Site() {
  return <><Outlet /><Toast /><ScrollRestoration /></>
}

export function InCloset() {
  const slug = useParams().closet ?? ''
  const account = useAccount(), closet = useClosetData(slug)
  const error = account.error ?? closet.error
  if (account.data && !account.data.own) return <NoCloset account={account.data} />
  if (error) return <Failed error={error} />
  if (!account.data || !closet.data) return <Loading />
  return <SiteContext value={{ account: account.data, closet: closet.data }}><Outlet key={slug} /></SiteContext>
}

export function Failed({ error }: { error: Refused }) {
  return error.status === 404 ? <NotFound /> : <Problem message={error.message} />
}
