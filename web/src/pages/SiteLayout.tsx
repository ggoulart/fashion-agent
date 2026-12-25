import { Outlet, ScrollRestoration } from 'react-router'
import { Toast } from '../components/Toast.tsx'

export function SiteLayout() {
  return <><Outlet /><Toast /><ScrollRestoration /></>
}
