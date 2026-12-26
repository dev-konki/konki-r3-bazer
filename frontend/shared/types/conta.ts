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
