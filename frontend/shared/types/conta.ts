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
  lojas: AcessoLoja[]
}

export interface Equipe {
  dono: string
  limite: number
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
  cidade: string
  uf: string
  ativa: boolean
  /** Ativa e com licença vigente ou em tolerância. */
  naVitrine: boolean
  empresa: EmpresaGerida
}

/** Resposta de quando o dono pode receber um convite. */
export interface DonoConvidado {
  id: string
  dono: Pessoa
  conviteEnviado: boolean
}
