export interface CamposBanner { titulo: string, texto: string }
export interface BannerGerido extends CamposBanner {
  id: string
  /** Chave da imagem, ou vazio. */
  imagem: string
  ativo: boolean
}
export interface BannersDaLoja {
  /** Zero quando o plano não inclui banners. Nulo sem licença. Os escondidos contam. */
  limite: number | null
  banners: BannerGerido[]
}
/** Para o cliente. */
export type BannerPublico = Omit<BannerGerido, 'id' | 'ativo'>
