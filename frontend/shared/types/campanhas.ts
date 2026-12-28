export type EspacoDoSite = 'inicio-topo' | 'inicio-meio' | 'busca'

/** Datas como 2026-12-31, com o fim incluído. */
export interface CamposCampanha {
  titulo: string
  texto: string
  inicio: string
  fim: string
  /** Só nas da loja. */
  produtos?: string[]
  /** Só nas do site. */
  espaco?: EspacoDoSite
  /** Quantos produtos cada loja pode indicar. Só nas do site. */
  maximoPorLoja?: number
}
export interface CampanhaGerida extends CamposCampanha {
  id: string
  /** Fim do endereço da página. */
  slug: string
  ativa: boolean
  situacao: PromocaoGerida['situacao']
  /** Da loja que olha. Vazio para a plataforma. */
  escolhidos: ProdutoDoDesconto[]
}
export interface CampanhaDoSite extends CampanhaGerida {
  espaco: EspacoDoSite
  maximoPorLoja: number
  /** Nulo enquanto a loja não responde. */
  participa: boolean | null
}
export interface CampanhasDaLoja {
  /** Zero quando o plano não inclui campanhas próprias. Nulo sem licença. */
  limite: number | null
  /** Só as próprias. */
  emUso: number
  campanhas: CampanhaGerida[]
  doSite: CampanhaDoSite[]
}
export interface CampanhasNaPlataforma {
  doSite: (Omit<CampanhaDoSite, 'participa'> & { lojas: { nome: string, produtos: string[] }[] })[]
  dasLojas: { loja: string, titulo: string, inicio: string, fim: string, produtos: number, situacao: CampanhaGerida['situacao'] }[]
}

/** O convite para a página de uma campanha, para o cliente. */
export interface FaixaPublica { slug: string, titulo: string, texto: string, fotos: string[] }
/** De uma campanha ou de uma coleção. */
export interface PaginaDoGrupo extends ListaPublica {
  titulo: string
  texto: string
  /** Vazio nas coleções. */
  fim: string
  /** Nome da loja, ou vazio nas campanhas do site. */
  loja: string
}
