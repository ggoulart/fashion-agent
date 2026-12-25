import type { ReactNode } from 'react'

export function Field({ label, error, children }: { label: string; error?: string; children: ReactNode }) {
  return <label className={'e-field' + (error ? ' e-bad' : '')}><span className="e-label">{label}</span>{children}{error && <span className="e-error">{error}</span>}</label>
}
