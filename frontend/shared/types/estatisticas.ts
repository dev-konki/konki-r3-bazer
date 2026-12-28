/** "contato" é telefone, Instagram, site ou mapa. */
export type TipoAcesso = 'visita' | 'whatsapp' | 'contato' | 'compartilhamento'
export interface NumerosContados {
  visitasLoja: number
  visitasProdutos: number
  whatsapp: number
  contatos: number
  compartilhamentos: number
  /** Usos registrados pela loja. */
  cupons: number
}
export interface ItemContado { nome: string, quantos: number }
/** De uma loja ou de todas. */
export interface PeriodoContado {
  /** Primeiro dia com alguma contagem. */
  desde: string | null
  inicio: string
  agora: NumerosContados
  /** O período de mesmo tamanho logo antes. Nulo se a contagem não o cobre inteiro. */
  antes: NumerosContados | null
  /** Visitas à loja e aos produtos, um número por dia. */
  porDia: number[]
}
export interface EstatisticasDaLoja extends PeriodoContado {
  produtos: Record<TipoAcesso, ItemContado[]>
  cupons: ItemContado[]
}
export interface ContadoDaLoja extends ItemContado { lojaId: string }
export interface RelatorioDaPlataforma extends PeriodoContado {
  hoje: {
    lojas: number
    lojasNaVitrine: number
    produtosNaVitrine: number
    clientes: number
    /** Terminam em até 30 dias, sem outra licença contratada. */
    vencendo: number
    /** O contratado por mês nas licenças em vigor, não o recebido. */
    receitaCentavos: number
  }
  /** Totais no fim de cada um dos 12 últimos meses. O mês vem como 2026-12. */
  meses: { mes: string, lojas: number, produtos: number, clientes: number }[]
  /** Quantas lojas em cada plano e, por fim, sem licença. */
  planos: ItemContado[]
  visitadas: ContadoDaLoja[]
  contatadas: ContadoDaLoja[]
  produtos: ContadoDaLoja[]
  cupons: ItemContado[]
}
