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
  /** Do produto mais recente que tem uma, ou vazio. */
  foto: string
}
export interface PaginaDaLoja { loja: LojaPublica, secoes: SecaoPublica[], cupons: CupomPublico[], banners: BannerPublico[], campanhas: FaixaPublica[], colecoes: ColecaoPublica[] }
export interface CupomPublico extends Pick<CamposCupom, 'codigo' | 'tipo' | 'quanto' | 'alcance' | 'minimoCentavos' | 'limitePorPessoa' | 'comPromocao' | 'fim'> { onde: string[] }
/** Preço nulo se a loja o esconde ou se só o produto não chega à compra mínima. */
export interface CupomNoProduto extends CupomPublico { precoCentavos: number | null }
export interface CartaoPublico {
  slug: string
  nome: string
  marca: string
  foto: string
  /** Já com a promoção. */
  precoCentavos: number | null
  /** Só em promoção: o preço de antes e o último dia. */
  precoAntesCentavos: number | null
  promocaoAte: string | null
  disponivel: boolean
  lancamento: boolean
  /** Slug da loja. */
  loja: string
  nomeLoja: string
}
export interface Opcao { valor: string, nome: string }
/** Só o que tem algum produto na vitrine. */
export interface FiltrosPublicos { secoes: SecaoPublica[], lojas: Opcao[], bairros: Opcao[], tags: Opcao[], campanhas: FaixaPublica[] }
export interface PaginaInicial { secoes: SecaoPublica[], recentes: CartaoPublico[], lojas: LojaNaLista[], noTopo: FaixaPublica[], noMeio: FaixaPublica[], colecoes: ColecaoPublica[] }
export interface LojaNaLista {
  slug: string
  nome: string
  cor: string
  logo: string
  descricao: string
  segmento: string
  bairro: string
  produtos: number
}
export interface ListaPublica { total: number, porPagina: number, produtos: CartaoPublico[] }
export interface ProdutoPublico extends CartaoPublico {
  descricao: string
  referencia: string
  secao: SecaoPublica
  caracteristicas: { nome: string, valor: string }[]
  variacoes: Variacao[]
  fotos: { arquivo: string, opcao: string }[]
  tags: Opcao[]
  /** Há algum cupom valendo para ele, mesmo que só para quem tem o código. */
  aceitaCupom: boolean
}
/** O produto vem nulo quando já esteve na vitrine e saiu. */
export interface PaginaDoProduto { loja: LojaPublica, produto: ProdutoPublico | null, outros: CartaoPublico[] }

export type TipoFavorito = 'produtos' | 'lojas'
/** Um produto é "loja/produto", com os slugs. */
export type ChavesFavoritas = Record<TipoFavorito, string[]>
/** Fora da vitrine, só vêm o nome e a loja. */
export interface Favoritos {
  produtos: (CartaoPublico & { naVitrine: boolean, lojaNaVitrine: boolean })[]
  lojas: (LojaNaLista & { naVitrine: boolean })[]
}
