import type { Fields } from '../domain/pieceForm.ts'
import type { Account, Closet } from '../domain/types.ts'

export type Saved = { piece: number; change: number; removed: boolean }

export class Refused extends Error {
  status: number
  constructor(message: string, status = 0) {
    super(message)
    this.status = status
  }
}

export const messageOf = (e: unknown) =>
  e instanceof Refused ? e.message : 'Algo deu errado nesta página. Recarregue e tente de novo.'

async function send<T>(method: string, path: string, body?: BodyInit): Promise<T> {
  let answer: Response
  try {
    answer = await fetch('/api/' + path, { method, body })
  } catch {
    throw new Refused('Sem resposta do closet. Confira a internet; se ela estiver boa, abra o closet em outra aba para entrar de novo.')
  }
  const data = await answer.json().catch(() => ({}))
  if (!answer.ok) {
    const text: string = data.error ?? 'não foi possível abrir o closet agora, tente de novo'
    throw new Refused(text.charAt(0).toUpperCase() + text.slice(1) + '.', answer.status)
  }
  return data
}

const json = <T>(method: string, path: string, body: unknown) => send<T>(method, path, JSON.stringify(body))

export const accountPath = 'account'
export const closetPath = (slug: string) => `closets/${encodeURIComponent(slug)}`

export const read = <T extends Account | Closet>(path: string) => send<T>('GET', path)

export const savePiece = (slug: string, id: number, fields: Partial<Fields>) =>
  id ? json<Saved>('PATCH', `${closetPath(slug)}/pieces/${id}`, fields) : json<Saved>('POST', `${closetPath(slug)}/pieces`, fields)

export const removePiece = (slug: string, id: number) => send<Saved>('DELETE', `${closetPath(slug)}/pieces/${id}`)

export const undo = (slug: string, change: number) => send<Saved>('POST', `${closetPath(slug)}/changes/${change}/undo`)

export const createCategory = (slug: string, kind: 'brand' | 'color', name: string) =>
  json<{ name: string }>('POST', `${closetPath(slug)}/categories`, { kind, name })

export const sendPhoto = (slug: string, file: File) => send<{ id: string }>('POST', `${closetPath(slug)}/photos`, file)

export const photoURL = (slug: string, id: string) => `/api/${closetPath(slug)}/photos/${id}.jpg`
