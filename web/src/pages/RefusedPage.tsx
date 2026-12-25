import { Refused } from '../api/client.ts'
import { NotFoundPage } from './NotFoundPage.tsx'
import { ProblemPage } from './ProblemPage.tsx'

export function RefusedPage({ error }: { error: Refused }) {
  return error.status === 404 ? <NotFoundPage /> : <ProblemPage message={error.message} />
}
