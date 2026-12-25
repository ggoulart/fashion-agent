import type { ReactNode } from 'react'

export function MessageView({ title, children, action }: { title: string; children?: ReactNode; action?: ReactNode }) {
  return <main className="closets"><h1>{title}</h1><p>{children}</p>{action && <div className="act">{action}</div>}</main>
}
