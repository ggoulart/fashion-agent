import type { Fact } from '../domain/pieceFacts.ts'

export const Facts = ({ facts }: { facts: Fact[] }) => <dl>{facts.map(f => <div key={f.label}><dt>{f.label}</dt><dd>{f.value}</dd></div>)}</dl>
