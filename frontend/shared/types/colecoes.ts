export interface CamposColecao {
  nome: string
  descricao: string
  produtos: string[]
}
export interface ColecaoGerida extends Omit<CamposColecao, 'produtos'> {
  id: string
  /** Fim do endereço da página. */
  slug: string
  publica: boolean
  escolhidos: ProdutoDoDesconto[]
}
export interface ColecoesDaLoja {
  /** Zero quando o plano não inclui coleções. Nulo sem licença. As escondidas contam. */
  limite: number | null
  colecoes: ColecaoGerida[]
}

/** Para o cliente. */
export interface ColecaoPublica {
  slug: string
  nome: string
  descricao: string
  fotos: string[]
  produtos: number
  /** Slug da loja. */
  loja: string
  nomeLoja: string
}
