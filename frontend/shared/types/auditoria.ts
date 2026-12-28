export interface RegistroDaAuditoria {
  id: string
  /** Como "produto.publicou". */
  acao: string
  dados: { de?: unknown, para?: unknown }
  /** Nulo se foi o sistema, o próprio cliente ou alguém que excluiu a conta. */
  autor: { id: string, nome: string, email: string } | null
  autorExcluido: boolean
  lojaId: string | null
  loja: string | null
  alvoId: string | null
  /** O nome atual ou, se o item já não existe, o último registrado. */
  alvo: string | null
  quando: string
}
export interface PaginaAuditoria {
  total: number
  porPagina: number
  itens: RegistroDaAuditoria[]
  /** Nomes do que os dados citam só pelo id. */
  nomes: Record<string, string>
}
/** Um campo que mudou, já em texto. "de" é nulo quando o registro só tem o valor novo, e "para", quando só tem o antigo. */
export interface MudancaNaAuditoria { campo: string, de: string | null, para: string | null }
