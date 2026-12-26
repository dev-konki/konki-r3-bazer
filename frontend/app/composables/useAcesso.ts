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

  /** Avisos calculados na hora, somados às notificações recebidas. */
  function avisosDaLoja(l: Loja) {
    const { uso } = useDados()
    const c = dados.value.configuracoes
    const u = uso(l)
    const lista: { titulo: string, texto: string }[] = []
    const situacao = situacaoLicenca(l.licenca)
    if (c.avisoVencimento && situacao === 'tolerancia') lista.push({ titulo: 'Licença vencida', texto: 'Renove antes do fim da tolerância para a página continuar no ar.' })
    if (situacao === 'vencida' || situacao === 'suspensa') lista.push({ titulo: `Licença ${situacao}`, texto: 'A página e os produtos estão escondidos. Nada foi apagado.' })
    if (c.avisoVencimento && situacao === 'vigente' && l.licenca.diasRestantes <= 30) lista.push({ titulo: 'Licença perto do vencimento', texto: `Vence em ${contar(l.licenca.diasRestantes, 'dia', 'dias')}.` })
    if (c.avisoLimite && u.publicados >= u.limiteProdutos * 0.8) lista.push({ titulo: 'Produtos perto do limite', texto: `${u.publicados} de ${u.limiteProdutos} produtos publicados.` })
    if (c.avisoLimite && u.usuarios >= u.limiteUsuarios) lista.push({ titulo: 'Equipe no limite', texto: `${u.usuarios} de ${u.limiteUsuarios} usuários.` })
    return lista
  }
  const notificacoesDe = (destino: string) => dados.value.notificacoes.filter(n => n.destino === destino)
  const naoLidas = (destino: string) => notificacoesDe(destino).filter(n => !n.lida).length

  return { eu, acesso, acessoA, secoesDe, pode, avisosDaLoja, notificacoesDe, naoLidas }
}
