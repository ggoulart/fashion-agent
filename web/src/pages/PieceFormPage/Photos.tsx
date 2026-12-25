import { useState } from 'react'
import { photoURL } from '../../api/client.ts'
import { Icon } from '../../components/Icon.tsx'
import { maxPhotos } from '../../domain/pieceForm.ts'

type Props = {
  slug: string
  photos: string[]
  fromShop: string
  sending: number
  error?: string
  onChange: (photos: string[]) => void
  onShop: (id: string) => void
  onFiles: (files: File[]) => void
}

export function Photos({ slug, photos, fromShop, sending, error, onChange, onShop, onFiles }: Props) {
  const [dragged, setDragged] = useState('')
  const cover = photos[0]
  const move = (id: string, to: number) => {
    const rest = photos.filter(p => p !== id)
    onChange([...rest.slice(0, to), id, ...rest.slice(to)])
  }
  const look = (id: string) => (id === fromShop ? 'e-shop' : undefined)

  return (
    <div className="e-photos" onDragOver={e => { if (!dragged) e.preventDefault() }}
      onDrop={e => { e.preventDefault(); if (!dragged) onFiles([...e.dataTransfer.files]) }}>
      <div className="e-tile e-big">{cover ? <img className={look(cover)} src={photoURL(slug, cover)} alt="Capa" /> : <Icon name="camera" size={40} />}</div>
      <ul className="e-thumbs">
        {photos.map((id, i) => (
          <li key={id} className={'e-tile' + (id === dragged ? ' e-dragged' : '')} draggable
            onDragStart={e => { setDragged(id); e.dataTransfer.effectAllowed = 'move' }}
            onDragEnd={() => setDragged('')}
            onDragOver={e => { e.preventDefault(); if (dragged && dragged !== id) move(dragged, i) }}>
            <img className={look(id)} src={photoURL(slug, id)} alt={`Foto ${i + 1}`} draggable={false} />
            {i === 0 ? <em>Capa</em> : <button type="button" className="e-cover" onClick={() => move(id, 0)}>Pôr na capa</button>}
            <button type="button" className="e-drop" aria-label={`Tirar a foto ${i + 1}`} onClick={() => onChange(photos.filter(p => p !== id))}><Icon name="close" size={16} /></button>
          </li>
        ))}
        {Array.from({ length: sending }, (_, i) => <li key={'s' + i} className="e-tile e-sending" role="status">Enviando…</li>)}
        {photos.length + sending < maxPhotos && (
          <li><label className={'e-add' + (error ? ' e-bad' : '')}>
            <input type="file" accept="image/jpeg,image/png" multiple data-field="photos" aria-invalid={!!error}
              onChange={e => { onFiles([...(e.target.files ?? [])]); e.target.value = '' }} />
            <Icon name="camera" size={26} />Foto</label></li>
        )}
      </ul>
      {error && <p className="e-error">{error}</p>}
      {photos.length > 1 && <p className="e-hint e-drag">Arraste para mudar a ordem. A primeira é a capa.</p>}
      {cover && <label className="e-check"><input type="checkbox" checked={cover === fromShop} onChange={e => onShop(e.target.checked ? cover : '')} />A capa é a foto da loja</label>}
    </div>
  )
}
