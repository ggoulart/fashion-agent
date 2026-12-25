export type Usage = { days: number; last: string }

export type Piece = {
  id: number; name: string; type: string; brand: string; doubt: string; link: string; linkText: string
  priceCents: number; layer: number; warmth: number; official: boolean
  colors: string[]; weathers: string[]; occasions: string[]; photos: string[]
  details: Record<string, string>
  usage: Usage
}

export type Look = {
  id: number; name: string; note: string; occasions: string[]
  pieces: number[]; missing: number; goodTo: number | null; usage: Usage
}

export type Group = { name: string; tab: string; types: string[] }

export type Closet = {
  slug: string; name: string; own: boolean; tshirt: number; groups: Group[]
  brands: string[]; colors: string[]; weathers: string[]; occasions: string[]
  pieces: Piece[]; looks: Look[]
}

export type Account = {
  email: string; name: string; family: string; own: string
  closets: { slug: string; name: string; pieces: number }[]
}
