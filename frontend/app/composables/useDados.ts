import { dadosIniciais, type Dados } from '~/mocks/dados'

/** Estado do protótipo. As alterações valem até recarregar a página. */
export function useDados() {
  const dados = useState<Dados>('dados', () => structuredClone(dadosIniciais))

  const loja = (id: string) => dados.value.lojas.find(l => l.id === id)
  const lojaPorSlug = (slug: string) => dados.value.lojas.find(l => l.slug === slug)
  const plano = (id: string) => dados.value.planos.find(p => p.id === id)
  const categoriaDe = (subcategoriaId: string) =>
    dados.value.categorias.find(c => c.subcategorias.some(s => s.id === subcategoriaId))
  const subcategoria = (id: string) =>
    categoriaDe(id)?.subcategorias.find(s => s.id === id)

  const lojasVisiveis = computed(() =>
    dados.value.lojas.filter(l => situacaoLicenca(l.licenca) !== 'vencida'))
  const produtosVisiveis = computed(() => {
    const ids = new Set(lojasVisiveis.value.map(l => l.id))
    return dados.value.produtos.filter(p => p.publicado && ids.has(p.lojaId))
  })

  const produtosDaLoja = (lojaId: string) => dados.value.produtos.filter(p => p.lojaId === lojaId)
  const uso = (l: Loja) => ({
    publicados: produtosDaLoja(l.id).filter(p => p.publicado).length,
    limiteProdutos: plano(l.licenca.planoId)?.limiteProdutos ?? 0,
    usuarios: l.equipe.length,
    limiteUsuarios: plano(l.licenca.planoId)?.limiteUsuarios ?? 0,
  })

  return {
    dados, loja, lojaPorSlug, plano, categoriaDe, subcategoria,
    lojasVisiveis, produtosVisiveis, produtosDaLoja, uso,
  }
}
