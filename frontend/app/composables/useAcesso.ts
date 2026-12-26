/** O que a pessoa que entrou pode fazer na loja aberta. */
export function useAcesso() {
  const { dados, loja } = useDados()
  const eu = useEu()
  const rota = useRouter().currentRoute
  const acessoA = (slug: string) => eu.value?.lojas.find(l => l.slug === slug)
  const acesso = computed(() => acessoA(String((rota.value.params as Record<string, string>).loja ?? '')))
  const podeEm = (l?: AcessoLoja, p?: Permissao) => !p || !!l && (l.dono || l.permissoes.includes(p))
  const pode = (p?: Permissao) => podeEm(acesso.value, p)
  /** As partes do painel que abrem para a pessoa. As que ainda são protótipo só existem nas lojas fictícias. */
  function secoesDe(slug: string) {
    const l = acessoA(slug)
    return secoesDaLoja(slug)
      .map(g => ({ ...g, itens: g.itens.filter(i => (i.pronta || loja(slug)) && podeEm(l, i.permissao)) }))
      .filter(g => g.itens.length)
  }

  const notificacoesDe = (destino: string) => dados.value.notificacoes.filter(n => n.destino === destino)

  return { eu, acesso, acessoA, secoesDe, pode, notificacoesDe }
}
