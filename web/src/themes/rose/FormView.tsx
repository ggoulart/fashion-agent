import type { ReactNode } from 'react'
import { TopMenu } from './TopMenu.tsx'

export function FormView({ children }: { children: ReactNode }) {
  return <><TopMenu /><main className="form">{children}</main></>
}
