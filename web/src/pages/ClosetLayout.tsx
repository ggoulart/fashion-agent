import { useRef } from 'react'
import { Outlet, useParams } from 'react-router'
import { prepareClosets, useAccount, useClosetData } from '../api/store.ts'
import { Menu } from '../components/Menu.tsx'
import { SiteContext } from '../hooks/useSite.ts'
import { LoadingPage } from './LoadingPage.tsx'
import { NoClosetPage } from './NoClosetPage.tsx'
import { RefusedPage } from './RefusedPage.tsx'

export function ClosetLayout() {
  const menu = useRef<HTMLDialogElement>(null)
  const slug = useParams().closet ?? ''
  const account = useAccount(), closet = useClosetData(slug)
  const error = account.error ?? closet.error
  if (account.data && !account.data.own) return <NoClosetPage account={account.data} />
  if (error) return <RefusedPage error={error} />
  if (!account.data || !closet.data) return <LoadingPage />
  const { closets } = account.data
  const openMenu = () => {
    menu.current?.showModal()
    prepareClosets(closets.map(c => c.slug))
  }
  return <SiteContext value={{ account: account.data, closet: closet.data, openMenu }}><Outlet key={slug} /><Menu dialog={menu} /></SiteContext>
}
