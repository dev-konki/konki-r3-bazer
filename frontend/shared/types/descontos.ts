/** O que promoções e cupons têm em comum. Datas como 2026-12-31, com o fim incluído. */
export interface CamposRegra {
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
export interface ProdutoDoDesconto {
  id: string
  nome: string
  precoCentavos: number | null
  publicado: boolean
  aceitaPromocao: boolean
  aceitaCupom: boolean
}
export interface CategoriaDoDesconto {
  id: string
  nome: string
  /** Da loja. Não vem para a plataforma. */
  produtos?: number
  subcategorias: { id: string, nome: string, produtos?: number }[]
}

export interface CamposPromocao extends CamposRegra { nome: string }
export interface PromocaoGerida extends CamposPromocao {
  id: string
  ativa: boolean
  situacao: 'noAr' | 'agendada' | 'pausada' | 'encerrada'
  /** Como "Feminino" e "Infantil: Meninas". */
  onde: string[]
  /** Preço nulo quando o produto fica de fora. */
  escolhidos: (ProdutoDoDesconto & { precoNaPromocao: number | null })[]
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

export interface CamposCupom extends CamposRegra {
  codigo: string
  minimoCentavos: number | null
  limiteUsos: number | null
  limitePorPessoa: number | null
  /** Aparece na página da loja. Senão, só funciona para quem tem o código. */
  publico: boolean
  /** Vale também para produtos em promoção. */
  comPromocao: boolean
}
export interface CupomGerido extends CamposCupom {
  id: string
  ativa: boolean
  situacao: 'valendo' | 'agendado' | 'pausado' | 'esgotado' | 'encerrado'
  onde: string[]
  escolhidos: ProdutoDoDesconto[]
  usos: number
  naoAceitam: number
}
export interface CuponsDaLoja {
  /** Zero quando o plano não inclui cupons. Nulo sem licença. */
  limite: number | null
  /** Só os próprios. */
  emUso: number
  cupons: CupomGerido[]
  /** Com os usos só desta loja. Resposta nula enquanto ela não decide. */
  daPlataforma: (CupomGerido & { aceita: boolean | null })[]
}
export interface CupomDaPlataforma extends CupomGerido { lojas: { nome: string, usos: number }[] }
export interface CupomConferido extends Pick<CamposRegra, 'tipo' | 'quanto' | 'alcance'> {
  codigo: string
  onde: string[]
  /** Até 20. */
  naoAceitam: string[]
  comPromocao: boolean
  pedeTelefone: boolean
  /** Vazio se pode ser usado. */
  problema: string
  descontoCentavos: number
  totalCentavos: number
}
export interface DescontoDeUmaLoja extends Pick<CamposRegra, 'tipo' | 'quanto' | 'alcance' | 'inicio' | 'fim'> {
  loja: string
  nome: string
  onde: string[]
  situacao: PromocaoGerida['situacao'] | CupomGerido['situacao']
}
export interface DescontosDasLojas { promocoes: DescontoDeUmaLoja[], cupons: DescontoDeUmaLoja[] }
