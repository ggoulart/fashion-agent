import assert from 'node:assert/strict'
import { test } from 'node:test'
import { blank, byHeat, changes, detailsFromRows, firstOf, fullLink } from './pieceForm.ts'
import { centsOf, priceText } from './money.ts'

test('prices are read as people type them', () => {
  for (const [text, want] of [
    ['', 0], ['200', 20000], ['200,00 €', 20000], ['31,05', 3105], ['31.05', 3105], ['31,5', 3150],
    ['1.234,50', 123450], ['1.234', 123400], ['€ 9,9', 990], ['abc', null], ['1,234', null], ['-5', null], ['1,2,3', null],
  ] as const) assert.equal(centsOf(text), want, text)
  assert.equal(priceText(3105), '31,05')
  assert.equal(priceText(0), '')
})

test('only what changed is sent', () => {
  const before = { ...blank, id: 3, name: 'Capa', colors: ['Preto'], photos: ['a', 'b'], official: true, details: { Material: 'lã', Corte: 'reto' } }
  assert.deepEqual(changes(before, { ...before }), {})
  assert.deepEqual(changes(before, { ...before, name: 'Casaco', colors: [] }), { name: 'Casaco', colors: [] })
  assert.deepEqual(changes(before, { ...before, photos: ['b', 'a'], official: false }), { photos: ['b', 'a'], official: false })
  assert.deepEqual(changes(before, { ...before, photos: ['a'] }), { photos: ['a'], official: true })
})

test('a detail removed is cleared, and one respelled is not', () => {
  const before = { ...blank, details: { Material: 'lã', Corte: 'reto' } }
  assert.deepEqual(changes(before, { ...before, details: { material: 'algodão' } }).details, { Corte: '', material: 'algodão' })
  assert.deepEqual(detailsFromRows([{ key: 1, label: ' Cano ', value: ' alto ' }, { key: 2, label: 'Vazio', value: '' }]), { Cano: 'alto' })
})

test('links and choices', () => {
  assert.equal(fullLink(' loja.example/x '), 'https://loja.example/x')
  assert.equal(fullLink('http://loja.example'), 'http://loja.example')
  assert.equal(fullLink(''), '')
  assert.deepEqual(firstOf(['a', 'b', 'c'], ['c', 'a'], 2), ['c', 'a', 'b'])
  assert.deepEqual(byHeat(['Calor', 'Camada', 'Frio', 'Meia estação']), ['Calor', 'Meia estação', 'Frio', 'Camada'])
})
