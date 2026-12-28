export type FormaDePagamento = 'pix' | 'boleto' | 'transferencia' | 'cartao' | 'dinheiro' | 'outra'

/** O que a loja tem a pagar pela licença. Datas como 2026-12-31. */
export interface Fatura {
  id: string
  numero: number
  lojaId: string
  loja: string
  plano: string
  valorCentavos: number
  periodoMeses: PlanoGerido['periodoMeses']
  emitidaEm: string
  vencimento: string
  /** Negativo depois do vencimento. */
  diasParaVencer: number
  situacao: 'aberta' | 'atrasada' | 'paga' | 'cancelada'
  pagoEm: string | null
  forma: FormaDePagamento | null
  /** Da licença que o pagamento criou. */
  licencaInicio: string | null
  licencaFim: string | null
}

/** Com o que a loja não vê. */
export interface FaturaGerida extends Fatura {
  observacao?: string
  licencaId?: string
  podeDesfazer?: boolean
}

export interface SomaDeFaturas { quantas: number, centavos: number }

export interface PaginaFaturas {
  total: number
  porPagina: number
  itens: FaturaGerida[]
  resumo: { aVencer: SomaDeFaturas, atrasadas: SomaDeFaturas, recebidas: SomaDeFaturas }
}

export interface FaturasDaLoja {
  faturas: Fatura[]
  comoPagar: string
}

export interface CobrancaDoSite {
  diasFatura: number
  comoPagar: string
}
