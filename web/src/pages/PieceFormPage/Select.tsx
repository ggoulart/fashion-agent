import { Icon } from '../../components/Icon.tsx'

export function Select({ label, field, value, error, onOpen }: { label: string; field: string; value: string; error?: string; onOpen: () => void }) {
  return <div className={'e-field' + (error ? ' e-bad' : '')}><span className="e-label" id={`e-${field}`}>{label}</span>
    <button type="button" className="e-select" data-field={field} aria-labelledby={`e-${field} e-${field}-now`} onClick={onOpen}>
      <span id={`e-${field}-now`}>{value || 'Escolher'}</span><Icon name="down" size={20} /></button>
    {error && <span className="e-error">{error}</span>}</div>
}
