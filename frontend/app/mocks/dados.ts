// Dados fictícios do protótipo de telas. Serão trocados pela API.

export interface Dados {
  categorias: Categoria[]
  planos: Plano[]
  empresas: Empresa[]
  lojas: Loja[]
  produtos: Produto[]
}

type Resumo = [
  lojaId: string, subcategoriaId: string, nome: string, preco: number | null,
  peca: Peca, cor: string, tags: string[], variacoes: Record<string, string[]>, publicado?: boolean,
]

const resumos: Resumo[] = [
  ['aurora', 'vestidos', 'Vestido midi de linho', 18990, 'vestido', '#c8553d', ['linho', 'verão'], { Tamanho: ['P', 'M', 'G'] }],
  ['aurora', 'saias', 'Saia evasê jeans', 12990, 'saia', '#3f6296', ['jeans'], { Tamanho: ['36', '38', '40', '42'] }],
  ['aurora', 'blusas', 'Camisa de viscose', 11990, 'camisa', '#7a9e7e', ['trabalho'], { Tamanho: ['P', 'M', 'G'], Cor: ['Verde', 'Branca'] }],
  ['aurora', 'bolsas', 'Bolsa estruturada', 15990, 'bolsa', '#8a5a44', ['couro sintético'], { Cor: ['Caramelo', 'Preta'] }],
  ['aurora', 'vestidos', 'Vestido de festa longo', null, 'vestido', '#5b2a86', ['festa'], { Tamanho: ['P', 'M'] }],
  ['aurora', 'blusas', 'Camiseta canelada', 5990, 'camiseta', '#d98fa5', ['básico'], { Tamanho: ['P', 'M', 'G'] }, false],
  ['trilho', 'camisetas', 'Camiseta oversized', 8990, 'camiseta', '#e0a526', ['streetwear', 'algodão'], { Tamanho: ['M', 'G', 'GG'], Cor: ['Mostarda', 'Preta', 'Branca'] }],
  ['trilho', 'calcas', 'Calça cargo', 17990, 'calca', '#5f6b4e', ['streetwear'], { Tamanho: ['38', '40', '42', '44'] }],
  ['trilho', 'casacos', 'Jaqueta corta-vento', 21990, 'jaqueta', '#2f7f86', ['inverno'], { Tamanho: ['M', 'G', 'GG'] }],
  ['trilho', 'camisetas', 'Camiseta estampada', 7990, 'camiseta', '#b8433f', ['streetwear'], { Tamanho: ['P', 'M', 'G'] }],
  ['passo', 'infantil-meninas', 'Vestido infantil', 7490, 'vestido', '#e58a3c', ['verão'], { Idade: ['2', '4', '6', '8'] }],
  ['passo', 'infantil-meninos', 'Short de moletom', 4990, 'short', '#4a6fa5', ['básico', 'algodão'], { Idade: ['4', '6', '8', '10'] }],
  ['passo', 'infantil-meninos', 'Camiseta infantil', 3990, 'camiseta', '#57a773', ['algodão'], { Idade: ['2', '4', '6'] }],
  ['alfaia', 'calcas', 'Calça de alfaiataria', 22990, 'calca', '#4b4e6d', ['trabalho'], { Tamanho: ['38', '40', '42', '44'] }],
  ['alfaia', 'camisas', 'Camisa social', 16990, 'camisa', '#8fb3d9', ['trabalho', 'algodão'], { Tamanho: ['P', 'M', 'G', 'GG'], Cor: ['Azul', 'Branca'] }],
  ['alfaia', 'casacos', 'Blazer de lã fria', 45990, 'jaqueta', '#6b4f3f', ['trabalho', 'festa'], { Tamanho: ['48', '50', '52'] }],
]

export function criarSlug(texto: string) {
  return texto.normalize('NFD').replace(/[\u0300-\u036f]/g, '').toLowerCase()
    .replace(/[^a-z0-9]+/g, '-').replace(/^-|-$/g, '')
}

export const dadosIniciais: Dados = {
  categorias: [
    { id: 'feminino', nome: 'Feminino', subcategorias: [
      { id: 'vestidos', nome: 'Vestidos' }, { id: 'saias', nome: 'Saias' }, { id: 'blusas', nome: 'Blusas e camisas' },
    ] },
    { id: 'masculino', nome: 'Masculino', subcategorias: [
      { id: 'camisetas', nome: 'Camisetas' }, { id: 'camisas', nome: 'Camisas' }, { id: 'calcas', nome: 'Calças' }, { id: 'casacos', nome: 'Casacos' },
    ] },
    { id: 'infantil', nome: 'Infantil', subcategorias: [
      { id: 'infantil-meninas', nome: 'Meninas' }, { id: 'infantil-meninos', nome: 'Meninos' },
    ] },
    { id: 'acessorios', nome: 'Acessórios', subcategorias: [{ id: 'bolsas', nome: 'Bolsas' }] },
  ],
  planos: [
    { id: 'arara', nome: 'Arara', limiteProdutos: 5, limiteUsuarios: 2, precoCentavos: 4990 },
    { id: 'vitrine', nome: 'Vitrine', limiteProdutos: 50, limiteUsuarios: 5, precoCentavos: 9990 },
    { id: 'galeria', nome: 'Galeria', limiteProdutos: 300, limiteUsuarios: 15, precoCentavos: 24990 },
  ],
  empresas: [
    { id: 'e1', nome: 'Grupo Horizonte', dono: 'Helena Prado', email: 'helena@exemplo.com' },
    { id: 'e2', nome: 'Alfaia Confecções', dono: 'Otávio Reis', email: 'otavio@exemplo.com' },
  ],
  lojas: [
    {
      id: 'aurora', empresaId: 'e1', nome: 'Ateliê Aurora', slug: 'atelie-aurora', cor: '#c8553d',
      descricao: 'Moda feminina em tecidos leves, com ajustes feitos na própria loja.',
      whatsapp: '5500900000001', endereco: 'Rua das Palmeiras, 120', cidade: 'Vila Serena', uf: 'SP',
      licenca: { planoId: 'arara', diasRestantes: 24, diasTolerancia: 7 },
      equipe: [
        { id: 'm1', nome: 'Bianca Lopes', email: 'bianca@exemplo.com', cargo: 'Gerente', permissoes: ['produtos.editar', 'produtos.publicar', 'loja.editar'] },
        { id: 'm2', nome: 'Caio Mendes', email: 'caio@exemplo.com', cargo: 'Vendedor', permissoes: ['produtos.editar'] },
      ],
    },
    {
      id: 'trilho', empresaId: 'e1', nome: 'Trilho Street', slug: 'trilho-street', cor: '#2f7f86',
      descricao: 'Streetwear de marcas independentes da região.',
      whatsapp: '5500900000002', endereco: 'Av. Central, 845', cidade: 'Vila Serena', uf: 'SP',
      licenca: { planoId: 'vitrine', diasRestantes: -3, diasTolerancia: 7 },
      equipe: [{ id: 'm3', nome: 'Davi Rocha', email: 'davi@exemplo.com', cargo: 'Vendedor', permissoes: ['produtos.editar', 'produtos.publicar'] }],
    },
    {
      id: 'passo', empresaId: 'e1', nome: 'Primeiro Passo', slug: 'primeiro-passo', cor: '#e58a3c',
      descricao: 'Roupas infantis confortáveis, do bebê aos 10 anos.',
      whatsapp: '5500900000003', endereco: 'Rua do Mercado, 33', cidade: 'Porto Claro', uf: 'SP',
      licenca: { planoId: 'arara', diasRestantes: 58, diasTolerancia: 7 },
      equipe: [],
    },
    {
      id: 'alfaia', empresaId: 'e2', nome: 'Alfaia', slug: 'alfaia', cor: '#4b4e6d',
      descricao: 'Alfaiataria masculina pronta e sob medida.',
      whatsapp: '5500900000004', endereco: 'Praça da Matriz, 7', cidade: 'Porto Claro', uf: 'SP',
      licenca: { planoId: 'vitrine', diasRestantes: 140, diasTolerancia: 7 },
      equipe: [],
    },
  ],
  produtos: resumos.map(([lojaId, subcategoriaId, nome, precoCentavos, peca, cor, tags, variacoes, publicado = true], i) => ({
    id: `p${i + 1}`,
    lojaId, subcategoriaId, nome, precoCentavos, peca, cor, tags, publicado,
    slug: criarSlug(nome),
    descricao: 'Texto de exemplo. Aqui a loja descreve o tecido, o caimento e os cuidados com a peça.',
    variacoes: Object.entries(variacoes).map(([n, valores]) => ({ nome: n, valores })),
  })),
}
