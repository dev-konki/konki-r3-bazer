/** Categorias, lojas, bairros e tags com produtos na vitrine. O menu do site e a busca usam a mesma resposta. */
export function useFiltrosDaVitrine() {
  return useFetch<FiltrosPublicos>('/api/vitrine/filtros', { key: 'filtros-da-vitrine', dedupe: 'defer' })
}

export type CategoriaDoMenu = { slug: string, nome: string, subs: FiltrosPublicos['secoes'] }
