import type { ReactNode } from 'react'

export function MessageView({ title, children, action }: { title: string; children?: ReactNode; action?: ReactNode }) {
  return <main className="piece message"><h1 className="name">{title}</h1><p className="empty">{children}</p>{action && <div className="act">{action}</div>}</main>
}
