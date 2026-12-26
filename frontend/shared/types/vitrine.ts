/** O que os clientes veem, vindo da API. Vem vazio o que a loja preferiu não mostrar. */
export interface LojaPublica {
  slug: string
  nome: string
  cor: string
  logo: string
  descricao: string
  whatsapp: string
  telefone: string
  instagram: string
  site: string
  endereco: string
  bairro: string
  cidade: string
  uf: string
  /** Chaves das imagens. A primeira é a capa. */
  fotos: string[]
}
export interface SecaoPublica {
  categoria: string
  nomeCategoria: string
  sub: string
  nome: string
  produtos: number
}
export interface PaginaDaLoja { loja: LojaPublica, secoes: SecaoPublica[] }
export interface CartaoPublico {
  slug: string
  nome: string
  marca: string
  foto: string
  precoCentavos: number | null
  disponivel: boolean
}
export interface ListaPublica { total: number, porPagina: number, produtos: CartaoPublico[] }
export interface ProdutoPublico extends CartaoPublico {
  descricao: string
  referencia: string
  secao: SecaoPublica
  caracteristicas: { nome: string, valor: string }[]
  variacoes: Variacao[]
  fotos: { arquivo: string, opcao: string }[]
}
/** O produto vem nulo quando já esteve na vitrine e saiu. */
export interface PaginaDoProduto { loja: LojaPublica, produto: ProdutoPublico | null, outros: CartaoPublico[] }
