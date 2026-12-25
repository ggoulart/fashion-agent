import type { ReactNode } from 'react'
import { Bar } from './Bar.tsx'
import { Tabs } from './Tabs.tsx'

export function FormView({ children }: { children: ReactNode }) {
  return <><Bar /><main className="form"><Tabs />{children}</main></>
}
