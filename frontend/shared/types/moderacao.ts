export type MotivoModeracao = 'falsificado' | 'imagem' | 'enganoso' | 'proibido' | 'ofensivo' | 'exposicao' | 'outro'
export type DecisaoModeracao = 'sem_problema' | 'corrigido' | 'retirado' | 'loja_desativada'
export type ListaDeCasos = 'fila' | 'encaminhados' | 'meus' | 'andamento' | 'encerrados'
export type AcaoModeracao = 'assumir' | 'devolver' | 'passar' | 'encaminhar' | 'anotar' | 'pedir_correcao' | 'sem_problema' | 'corrigido' | 'retirar' | 'desativar_loja' | 'reabrir'

export interface CasoNaLista {
  id: string
  numero: number
  alvo: 'loja' | 'produto'
  /** Vazio quando o caso é da loja. */
  produto: string
  loja: string
  origem: 'denuncia' | 'conferencia'
  motivo: MotivoModeracao
  urgente: boolean
  /** "loja": esperando a correção dela. */
  situacao: 'fila' | 'analise' | 'loja' | 'encerrado'
  responsavel: string | null
  encaminhado: boolean
  prazo: string
  atrasado: boolean
  /** A última. Num caso reaberto, é a de antes. */
  decisao: DecisaoModeracao | null
  contestado: boolean
  quantasDenuncias: number
  abertoEm: string
  encerradoEm: string | null
  daMinhaLoja: boolean
}
export interface PaginaCasos { total: number, porPagina: number, casos: CasoNaLista[] }

export interface EventoDoCaso {
  tipo: AcaoModeracao | 'abrir' | 'responder' | 'contestar' | 'saiu'
  texto: string
  /** Nulo se a pessoa excluiu a conta. */
  quem: string | null
  para: string | null
  /** A loja também vê. */
  paraLoja: boolean
  quando: string
}
export interface CasoDaModeracao extends CasoNaLista {
  dadosDaLoja: { id: string, slug: string, ativa: boolean, descricao: string, logo: string, procedentes: number }
  dadosDoProduto: {
    id: string, slug: string, nome: string, marca: string, descricao: string, precoCentavos: number | null, fotos: string[]
    naVitrine: boolean, retirado: boolean
    /** Última mudança da loja depois de o caso ser aberto. */
    mudouEm: string | null
  } | null
  lojaSabe: boolean
  denuncias: { motivo: MotivoModeracao, texto: string, quando: string }[]
  eventos: EventoDoCaso[]
  outros: CasoNaLista[]
  acoes: AcaoModeracao[]
}
export interface ContagensModeracao { fila: number, encaminhados: number, meus: number, atrasados: number, conferir: number }
export interface ColegaModeracao { id: string, nome: string, admin: boolean }

export interface ProdutoParaConferir {
  id: string
  slug: string
  nome: string
  marca: string
  descricao: string
  precoCentavos: number | null
  fotos: string[]
  subcategoria: string
  loja: string
  lojaSlug: string
  versao: string
}
export interface PaginaConferencia { total: number, porPagina: number, produtos: ProdutoParaConferir[] }

export interface Moderador {
  id: string
  nome: string
  email: string
  convitePendente: boolean
  admin: boolean
  abertos: number
  atrasados: number
  /** Decisões nos últimos 30 dias. */
  encerrados: number
}

/** O caso como a loja o vê. */
export interface CasoDaLoja {
  id: string
  numero: number
  alvo: 'loja' | 'produto'
  produto: string
  produtoId: string | null
  motivo: MotivoModeracao
  situacao: 'loja' | 'analise' | 'encerrado'
  prazo: string
  decisao: DecisaoModeracao | null
  pode: 'responder' | 'contestar' | ''
  conversas: { tipo: EventoDoCaso['tipo'], texto: string, quando: string }[]
}
