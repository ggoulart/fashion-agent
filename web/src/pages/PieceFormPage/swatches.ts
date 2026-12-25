export const swatches: Record<string, string> = {
  'Preto': '#111', 'Branco': '#fff', 'Cinza': '#9a9ca3', 'Cinza-chumbo': '#4b4e55', 'Preto desbotado': '#3d3d3f',
  'Azul': '#2f7fb5', 'Azul escuro': '#24365e', 'Azul-marinho': '#1d2a4a', 'Azul petróleo': '#17596a', 'Verde': '#2f8052',
  'Vermelho': '#d3192c', 'Bordô': '#6e1526', 'Laranja': '#e8661b', 'Ferrugem': '#a5492a', 'Amarelo': '#f2c230',
  'Rosa': '#ef9dbb', 'Nude rosado': '#dcb0a0', 'Cor da pele': '#e2b998', 'Roxo': '#6d3fa0', 'Marrom': '#6b4128',
  'Caramelo': '#b87436', 'Bege': '#d9c3a0',
  'Dourado': 'linear-gradient(135deg,#a97c25,#f3dc97,#b98a2f)', 'Prata': 'linear-gradient(135deg,#9a9da3,#f1f2f4,#a6a9af)',
  'Grafite metalizado': 'linear-gradient(135deg,#3c3f44,#8b8f96,#44474c)',
  'Transparente': 'repeating-conic-gradient(#c9cbd0 0 25%,#fff 0 50%) 0 0/14px 14px',
  'Leopardo': 'radial-gradient(circle at 30% 30%,#4a2c14 0 14%,#0000 15%),radial-gradient(circle at 70% 62%,#4a2c14 0 16%,#0000 17%),radial-gradient(circle at 28% 78%,#4a2c14 0 11%,#0000 12%),#c9954f',
  'Preto estampado': 'repeating-linear-gradient(45deg,#111 0 5px,#8d9096 5px 7px)',
}

export const swatch = (color: string): string | undefined => swatches[color]
