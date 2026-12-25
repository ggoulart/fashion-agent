// centsOf reads a price as people type it in Brazil or in Germany; null if it is not one.
export function centsOf(text: string): number | null {
  let s = text.replace(/[€\s]/g, '')
  if (!s) return 0
  if (s.includes(',')) s = s.replace(/\.(?=\d{3}(\D|$))/g, '').replace(',', '.')
  else if (/^\d{1,3}(\.\d{3})+$/.test(s)) s = s.replaceAll('.', '')
  return /^\d+(\.\d{1,2})?$/.test(s) ? Math.round(Number(s) * 100) : null
}

export const priceText = (cents: number) => (cents ? (cents / 100).toFixed(2).replace('.', ',') : '')
