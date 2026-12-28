/** Respostas da API sobre quem entrou e a equipe das lojas. */
export interface AcessoLoja {
  id: string
  slug: string
  nome: string
  dono: boolean
  cargo: string
  permissoes: Permissao[]
}

export interface Eu {
  id: string
  nome: string
  email: string
  adminPlataforma: boolean
  /** Trata denúncias, sem administrar. */
  moderador: boolean
  /** Da versão atual. */
  aceitouTermos: boolean
  lojas: AcessoLoja[]
}

export interface Equipe {
  dono: string
  limite: number
  /** Sem licença, ninguém novo entra. */
  licenciada: boolean
  membros: Membro[]
}

/** Como a pessoa entra. Cada tipo tem a própria organização no Zitadel. */
export type TipoConta = 'lojista' | 'cliente'

export interface Pessoa {
  id: string
  nome: string
  email: string
  convitePendente: boolean
}

export interface EmpresaGerida {
  id: string
  nome: string
  dono: Pessoa
}

/** Loja como a plataforma a vê, já vinda da API. */
export interface LojaGerida {
  id: string
  nome: string
  slug: string
  whatsapp: string
  endereco: string
  ativa: boolean
  /** Escolha da própria loja. */
  exibir: boolean
  /** Vigente ou em tolerância. */
  licenciada: boolean
  /** Ativa, exibida e licenciada. */
  naVitrine: boolean
  empresa: EmpresaGerida
}

/** Resposta de quando o dono pode receber um convite. */
export interface DonoConvidado {
  id: string
  dono: Pessoa
  conviteEnviado: boolean
}

/** Dados que a própria loja mantém. */
export interface DadosDaLoja {
  nome: string
  razaoSocial: string
  cnpj: string
  segmento: string
  cor: string
  descricao: string
  whatsapp: string
  telefone: string
  instagram: string
  site: string
  endereco: string
  bairro: string
}

export interface RespostaDados {
  dados: DadosDaLoja
  /** Chave da imagem, ou vazio. */
  logo: string
  /** A primeira é a capa. */
  fotos: FotoGerida[]
  exibicao: { exibir: boolean, ocultos: CampoPublico[] }
  segmentos: string[]
}

export interface AvisoDaLoja {
  tipo: 'licenca' | 'fatura' | 'revisao' | 'produtos' | 'limite' | 'cupom' | 'campanha' | 'moderacao'
  titulo: string
  texto: string
  /** Parte do painel da loja onde se resolve. */
  caminho: string
}

export interface ClienteNaLista {
  id: string
  nome: string
  email: string
  bloqueado: boolean
  desde: string
  ultimoAcesso: string
}
/** Quem tem conta para cuidar de lojas. Sem vínculos, saiu de todas. */
export interface Lojista extends Pessoa { dono: boolean, vinculos: string[] }
export interface PaginaLojistas { total: number, porPagina: number, lojistas: Lojista[] }
export interface PaginaClientes { total: number, porPagina: number, clientes: ClienteNaLista[] }
