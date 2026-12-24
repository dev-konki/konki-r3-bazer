export type Peca = 'camiseta' | 'camisa' | 'vestido' | 'saia' | 'calca' | 'short' | 'jaqueta' | 'bolsa'

export interface Subcategoria {
  id: string
  nome: string
}

export interface Categoria {
  id: string
  nome: string
  subcategorias: Subcategoria[]
}

export interface Variacao {
  nome: string
  valores: string[]
}

export interface Produto {
  id: string
  lojaId: string
  subcategoriaId: string
  nome: string
  slug: string
  descricao: string
  /** Nulo quando a loja prefere informar o preço no contato. */
  precoCentavos: number | null
  tags: string[]
  variacoes: Variacao[]
  publicado: boolean
  /** Só no protótipo: desenho usado no lugar da foto. */
  peca: Peca
  cor: string
}

export interface Plano {
  id: string
  nome: string
  limiteProdutos: number
  limiteUsuarios: number
  precoCentavos: number
}

export interface Licenca {
  planoId: string
  /** Negativo depois do vencimento. */
  diasRestantes: number
  diasTolerancia: number
}

export type Permissao = 'produtos.editar' | 'produtos.publicar' | 'loja.editar' | 'equipe.gerenciar'

export interface Membro {
  id: string
  nome: string
  email: string
  cargo: string
  permissoes: Permissao[]
}

export interface Loja {
  id: string
  empresaId: string
  nome: string
  slug: string
  descricao: string
  whatsapp: string
  endereco: string
  cidade: string
  uf: string
  cor: string
  licenca: Licenca
  equipe: Membro[]
}

export interface Empresa {
  id: string
  nome: string
  dono: string
  email: string
}
