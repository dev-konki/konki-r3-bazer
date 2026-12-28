/** "contato" é telefone, Instagram, site ou mapa. */
export type TipoAcesso = 'visita' | 'whatsapp' | 'contato' | 'compartilhamento'
export interface NumerosDaLoja {
  visitasLoja: number
  visitasProdutos: number
  whatsapp: number
  contatos: number
  compartilhamentos: number
  /** Usos registrados pela loja. */
  cupons: number
}
export interface ItemContado { nome: string, quantos: number }
export interface EstatisticasDaLoja {
  /** Primeiro dia com alguma contagem. */
  desde: string | null
  inicio: string
  agora: NumerosDaLoja
  /** O período de mesmo tamanho logo antes. Nulo se a contagem não o cobre inteiro. */
  antes: NumerosDaLoja | null
  /** Visitas à loja e aos produtos, um número por dia. */
  porDia: number[]
  produtos: Record<TipoAcesso, ItemContado[]>
  cupons: ItemContado[]
}
