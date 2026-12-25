import { useEffect, useState } from 'react'

// useSearchText keeps what is being typed, spaces included, apart from the address.
export function useSearchText(text: string, search: (text: string) => void) {
  const [typed, setTyped] = useState(text)
  useEffect(() => { setTyped(now => (now.trim() === text ? now : text)) }, [text])
  return { value: typed, onChange: (e: { target: { value: string } }) => { setTyped(e.target.value); search(e.target.value.trim()) } }
}
