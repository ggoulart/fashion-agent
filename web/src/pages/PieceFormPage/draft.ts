import { centsOf, priceText } from '../../domain/money.ts'
import { detailsFromRows, type Fields, fullLink, type Row } from '../../domain/pieceForm.ts'

export type Draft = Omit<Fields, 'priceCents' | 'official' | 'details'> & { price: string; fromShop: string; rows: Row[] }

export const draftOf = (p: Fields): Draft => ({
  ...p, price: priceText(p.priceCents), fromShop: p.official ? p.photos[0] ?? '' : '',
  rows: Object.entries(p.details).map(([label, value], key) => ({ key, label, value })),
})

export const pieceOf = ({ price, fromShop, rows, ...d }: Draft): Fields => ({
  ...d, name: d.name.trim(), doubt: d.doubt.trim(), linkText: d.linkText.trim(), link: fullLink(d.link), priceCents: centsOf(price) ?? 0,
  official: !!fromShop && d.photos[0] === fromShop, details: detailsFromRows(rows),
})
