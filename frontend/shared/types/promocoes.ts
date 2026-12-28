/** O que a loja preenche. Datas como 2026-12-31, com o fim incluído. */
export interface CamposPromocao {
  nome: string
  tipo: 'percentual' | 'valor'
  /** Porcentagem inteira, ou centavos. */
  quanto: number
  alcance: 'loja' | 'categorias' | 'produtos'
  /** Categorias inteiras, com as subcategorias que vierem a ter. */
  categorias: string[]
  subcategorias: string[]
  produtos: string[]
  inicio: string
  fim: string
}
export interface ProdutoDaPromocao {
  id: string
  nome: string
  precoCentavos: number | null
  publicado: boolean
  aceitaPromocao: boolean
  /** Nulo quando fica de fora. */
  precoNaPromocao: number | null
}
export interface PromocaoGerida extends CamposPromocao {
  id: string
  ativa: boolean
  situacao: 'noAr' | 'agendada' | 'pausada' | 'encerrada'
  /** Como "Feminino" e "Infantil: Meninas". */
  onde: string[]
  escolhidos: ProdutoDaPromocao[]
  entram: number
  naoAceitam: number
  semPreco: number
}
export interface PromocoesDaLoja {
  /** Zero quando o plano não inclui promoções. Nulo sem licença. */
  limite: number | null
  emUso: number
  promocoes: PromocaoGerida[]
}
export interface CategoriaDaPromocao {
  id: string
  nome: string
  produtos: number
  subcategorias: { id: string, nome: string, produtos: number }[]
}
