/** Quem está usando o painel da loja. No protótipo a pessoa é escolhida no menu; vazio é o dono. */
export function useAcesso() {
  const { dados, loja } = useDados()
  const membroId = useState('membro', () => '')
  const rota = useRouter().currentRoute
  const membro = computed(() => rota.value.path.startsWith('/painel')
    ? loja(String((rota.value.params as Record<string, string>).loja ?? ''))?.equipe.find(m => m.id === membroId.value)
    : undefined)
  const pode = (p?: Permissao) => !p || !membro.value || (!membro.value.bloqueado && membro.value.permissoes.includes(p))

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

  return { membroId, membro, pode, avisosDaLoja, notificacoesDe, naoLidas }
}
