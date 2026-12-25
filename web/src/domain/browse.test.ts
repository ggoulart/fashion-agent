import assert from 'node:assert/strict'
import { test } from 'node:test'
import { browse, closetURL, occasionsOf, ordered, shelves, tabsOf } from './browse.ts'
import { aboutLook, byWeight, looksWith, missingText, newestLooks } from './lookFacts.ts'
import { detailsOf, price, shopOf, tagsOf, usedText, warmthOf } from './pieceFacts.ts'
import { blank } from './pieceForm.ts'
import type { Closet, Look, Piece } from './types.ts'

const never = { days: 0, last: '' }
const piece = (p: Partial<Piece>): Piece => ({ ...blank, usage: never, ...p })
const look = (l: Partial<Look>): Look => ({ id: 1, name: '', note: '', occasions: [], pieces: [], missing: 0, goodTo: null, usage: never, ...l })

const closet: Closet = {
  slug: 'um', name: 'Closet A', own: true, tshirt: 17, brands: [], colors: [], weathers: [], occasions: [],
  groups: [
    { name: 'Blusas', tab: 'Roupas', types: ['Blusa', 'Tricô'] }, { name: 'Calçados', tab: 'Calçados', types: ['Bota'] },
    { name: 'Acessórios', tab: 'Acessórios', types: ['Relógio'] },
  ],
  pieces: [
    piece({ id: 1, name: 'Regata', type: 'Blusa', colors: ['Preto'], weathers: ['Calor'], brand: 'Adidas' }),
    piece({ id: 2, name: 'Blusa de lã', type: 'Tricô', colors: ['Preto', 'Branco'], weathers: ['Frio'], official: true, photos: ['x'], details: { Decote: 'V' } }),
    piece({ id: 3, name: 'Cano alto', type: 'Bota', colors: ['Cinza'], weathers: ['Frio'] }),
    piece({ id: 14, name: 'Capa', doubt: 'falta o tamanho' }),
  ],
  looks: [
    look({ id: 2, occasions: ['Jantar', 'Trabalho'], pieces: [2, 1, 3, 14], missing: 1 }),
    look({ id: 1, occasions: ['Trabalho'], pieces: [1, 3], goodTo: 4 }),
  ],
}

const ids = (query: string) => {
  const b = browse(closet, new URLSearchParams(query))
  return ordered(closet, b).map(p => p.id).join(' ')
}

test('filters find the pieces', () => {
  for (const [query, want] of Object.entries({
    '': '1 2 3 14', 'tab=roupas': '1 2', 'tab=calcados': '3', 'tab=Calçados': '3', 'tab=acessorios': '1 2 3 14',
    'group=Outros': '14', 'group=Blusas': '1 2', 'group=Blusas&weather=Frio': '2', 'color=Branco&color=Cinza': '2 3', 'color=Preto&weather=Calor': '1',
    'color=Preto&weather=Calor&brand=Nike': '1', 'brand=Sem marca': '2 3 14', 'search=la': '2', 'search=%231': '1', 'search=1': '1', 'search=nada': '',
    'search=decote v': '2', 'view=new': '14 3 2 1', 'view=new&color=Preto': '2 1', 'view=check': '14', 'view=check&search=regata': '', 'view=other': '1 2 3 14',
  })) assert.equal(ids(query), want, query)
})

test('a tab needs pieces, and follows the order of its groups', () => {
  assert.deepEqual(tabsOf(closet), ['Roupas', 'Calçados'])
  const groups = [{ name: 'Casacos', tab: 'Roupas', types: ['Casaco'] }, { name: 'Blusas', tab: 'Roupas', types: ['Blusa'] }]
  const other = { ...closet, groups, pieces: [piece({ id: 1, type: 'Blusa' }), piece({ id: 2, type: 'Casaco' }), piece({ id: 3, type: 'Casaco' })] }
  const b = browse(other, new URLSearchParams('tab=Roupas'))
  assert.deepEqual(ordered(other, b).map(p => p.id), [2, 3, 1])
  assert.deepEqual(b.groups, ['Casacos', 'Blusas'])
  assert.equal(browse(other, new URLSearchParams('tab=Roupas&group=Blusas')).group, 'Blusas')
})

test('each group has its own order', () => {
  const order = (name: string, types: string[], ...pieces: Partial<Piece>[]) => {
    const other = { ...closet, groups: [{ name, tab: 'Roupas', types }], pieces: pieces.map((p, i) => piece({ type: types[0], ...p, id: i + 1 })) }
    return ordered(other, browse(other, new URLSearchParams({ group: name }))).map(p => p.id)
  }
  assert.deepEqual(order('Blusas', ['Blusa', 'Tricô'], { colors: ['Preto'] }, { type: 'Tricô', colors: ['Branco'] }, {}, { colors: ['Branco'] }), [4, 1, 3, 2])
  assert.deepEqual(order('Casacos', ['Agasalho', 'Blazer'], {}, { warmth: 9 }, { warmth: 3, type: 'Blazer' }, { warmth: 5 }), [3, 4, 2, 1])
  assert.deepEqual(order('Relógios', ['Relógio'], { occasions: ['Esporte', 'Dia a dia'] }, { occasions: ['Formal casual', 'Dia a dia'], colors: ['Azul-marinho'] },
    { occasions: ['Dia a dia', 'Formal casual'], colors: ['Vermelho'] }, { occasions: ['Formal'] }, {}), [4, 3, 2, 1, 5])
  const team = (Time: string, Temporada: string, type = 'Camisa de futebol') => ({ type, details: { Time, Temporada } })
  assert.deepEqual(order('Camisas de time', ['Camisa de futebol', 'Regata de basquete'], team('Inter', '2003, titular'), team('Seleção do Japão', '2016/17'), team('Inter', '2019/20'),
    team('Lakers', '1999/00', 'Regata de basquete'), team('Inter', ''), team('Seleção da França', '2020 a 2022')), [3, 1, 5, 6, 2, 4])
})

test('filters tell what is chosen', () => {
  const b = browse(closet, new URLSearchParams('color=Preto&color=Cinza&tab=roupas'))
  assert.deepEqual(b.chosen, [{ key: 'color', value: 'Preto' }])
  assert.equal(b.dimensions.find(d => d.key === 'color')?.chosen, 1)
  assert.equal(b.dimensions.some(d => d.key === 'occasion'), false)
  assert.equal(b.plain, false)
  assert.equal(browse(closet, new URLSearchParams('tab=roupas')).plain, true)
})

test('shelves show the photo of the shop', () => {
  const pieces = [piece({ id: 1, type: 'Blusa', photos: ['shop'], official: true }), piece({ id: 2, type: 'Blusa', photos: ['home'] }), piece({ id: 3 })]
  assert.deepEqual(shelves({ ...closet, pieces }), [{ name: 'Blusas', tab: 'Roupas', photo: 'shop', pieces: 2 }, { name: 'Outros', tab: '', photo: '', pieces: 1 }])
})

test('looks', () => {
  assert.deepEqual(occasionsOf(closet), ['Jantar', 'Trabalho'])
  assert.deepEqual(newestLooks(closet).map(l => l.id), [1, 2])
  assert.deepEqual(newestLooks({ ...closet, looks: [look({ id: 1, pieces: [1] }), look({ id: 2, pieces: [99], missing: 1 }), look({ id: 3, pieces: [3] })] }).map(l => l.id), [3, 1])
  assert.deepEqual(looksWith(closet, closet.pieces[1]!).map(l => l.id), [2])
  assert.deepEqual(closet.looks.map(aboutLook), ['falta uma peça', 'até 4 °C'])
  assert.match(missingText(look({ missing: 2 })), /^Faltam 2 peças, que saíram/)
})

test('facts of a piece', () => {
  const p = piece({ type: 'Tricô', colors: ['Preto'], brand: 'Loja', priceCents: 3105, link: 'https://www.loja.example/x', layer: 3, warmth: 18, details: { Decote: 'V', Ajuste: 'Slim', Material: 'lã' } })
  assert.equal(price(p), '31,05 €')
  assert.equal(shopOf(p), 'loja.example')
  assert.equal(shopOf(piece({})), '')
  assert.deepEqual(tagsOf(p), ['Tricô', 'Preto', 'Loja'])
  assert.deepEqual(detailsOf(p).map(d => d.label), ['Material', 'Ajuste', 'Decote'])
  assert.deepEqual(warmthOf(p, 17).map(f => f.value), ['Por fora', '18 °C', 'até -1 °C'])
  assert.equal(warmthOf(p, 0).length, 2)
  assert.equal(usedText('Usada', { days: 6, last: '2026-12-24' }), 'Usada 6 vezes, a última em 24/12/2026')
  assert.equal(usedText('Usado', { days: 1, last: '2027-03-02' }), 'Usado 1 vez, em 02/03/2027')
  assert.equal(usedText('Usado', never), '')
})

test('addresses', () => {
  assert.equal(closetURL('um'), '/um/')
  assert.equal(closetURL('um', { tab: 'Calçados', group: '' }), '/um/?tab=Cal%C3%A7ados')
})

test('a look shows clothes larger than accessories, from head to toe', () => {
  const groups = [
    { name: 'Blusas e camisas', tab: 'Roupas', types: ['Camiseta'] }, { name: 'Calças', tab: 'Roupas', types: ['Calça'] },
    { name: 'Casacos', tab: 'Roupas', types: ['Agasalho'] }, { name: 'Botas', tab: 'Calçados', types: ['Bota'] },
    { name: 'Relógios', tab: 'Acessórios', types: ['Relógio'] }, { name: 'Óculos', tab: 'Acessórios', types: ['Óculos'] },
    { name: 'Cintos, cachecóis e luvas', tab: 'Acessórios', types: ['Cachecol', 'Cinto', 'Luva'] },
    { name: 'Bonés e gorros', tab: 'Acessórios', types: ['Gorro'] },
  ]
  const pieces = [
    piece({ id: 1, type: 'Agasalho', layer: 3 }), piece({ id: 2, type: 'Agasalho', layer: 2 }), piece({ id: 3, type: 'Calça' }), piece({ id: 4, type: 'Bota' }),
    piece({ id: 5, type: 'Camiseta' }), piece({ id: 6, type: 'Cachecol' }), piece({ id: 7, type: 'Relógio' }), piece({ id: 8, type: 'Óculos' }),
    piece({ id: 9, type: 'Cinto' }), piece({ id: 10, type: 'Camiseta' }), piece({ id: 11, type: 'Camiseta' }),
    piece({ id: 12, type: 'Gorro' }), piece({ id: 13, type: 'Luva' }),
  ]
  const shown = (...worn: number[]) => {
    const { main, medium, small, hidden } = byWeight({ ...closet, groups, pieces }, look({ pieces: worn }))
    return [main?.id, medium.map(p => p.id), small.map(p => p.id), hidden]
  }
  assert.deepEqual(shown(1, 2, 3, 4, 5, 6, 7, 8), [1, [2, 5, 3, 4], [8, 6, 7], 0])
  assert.deepEqual(shown(3, 9, 7, 5, 8, 6), [5, [3], [8, 6, 7, 9], 0])
  assert.deepEqual(shown(4, 3, 11, 10, 5, 2, 1, 7), [1, [2, 11, 10, 4], [7], 2])
  assert.deepEqual(shown(1, 13, 12, 9, 6, 7, 8), [1, [], [12, 6, 7], 3])
  assert.deepEqual(shown(1, 13, 12, 6, 7, 9), [1, [], [12, 6, 7], 2])
  assert.deepEqual(shown(1, 9, 13, 8, 7, 6), [1, [], [8, 6, 7], 2])
  assert.deepEqual(shown(7, 4), [4, [], [7], 0])
  assert.deepEqual(shown(7), [7, [], [], 0])
  assert.deepEqual(shown(99), [undefined, [], [], 0])
})
