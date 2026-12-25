export type Saved = { piece: number; change: number; removed: boolean }

export class Refused extends Error {}

async function send<T>(method: string, url: string, body?: BodyInit): Promise<T> {
  let answer: Response
  try {
    answer = await fetch(url, { method, body })
  } catch {
    throw new Refused('Sem resposta do closet. Confira a internet; se ela estiver boa, abra o closet em outra aba para entrar de novo.')
  }
  const data = await answer.json().catch(() => ({}))
  if (!answer.ok) {
    const text: string = data.error ?? 'não foi possível salvar agora, tente de novo'
    throw new Refused(text.charAt(0).toUpperCase() + text.slice(1) + '.')
  }
  return data
}

const json = <T>(method: string, url: string, body: unknown) => send<T>(method, url, JSON.stringify(body))

export const savePiece = (closet: string, id: number, fields: object) =>
  id ? json<Saved>('PATCH', `/${closet}/pecas/${id}`, fields) : json<Saved>('POST', `/${closet}/pecas`, fields)

export const removePiece = (closet: string, id: number) => send<Saved>('DELETE', `/${closet}/pecas/${id}`)

export const createCategory = (closet: string, kind: 'marca' | 'cor', name: string) =>
  json<{ name: string }>('POST', `/${closet}/categorias`, { kind, name })

export const sendPhoto = (closet: string, file: File) => send<{ id: string }>('POST', `/${closet}/fotos`, file)

export const photoURL = (closet: string, id: string) => `/${closet}/fotos/${id}.jpg`

// The next page shows the message (toast.js), and the pages kept by the
// browser from before the change load again.
export function leaveSaved(closet: string, saved: Saved, text: string, to: string) {
  sessionStorage.setItem('toast', JSON.stringify({ text, undo: `/${closet}/mudancas/${saved.change}/desfazer`, closet }))
  sessionStorage.setItem('changed', String(Date.now()))
  const cameFromThere = document.referrer === new URL(to, location.href).href
  if (cameFromThere && history.length > 1) history.back()
  else location.replace(to)
}
