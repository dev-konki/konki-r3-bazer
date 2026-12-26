/** Ações que deixam rastro: auditoria, notificações e mudanças de situação. */
export function useAcoes() {
  const { dados, loja, plano, empresa, uso } = useDados()
  const { membro } = useAcesso()
  const { avisar } = useAviso()
  const rota = useRouter().currentRoute

  function registrar(acao: string, alvo: string, extra: Pick<Registro, 'lojaId' | 'de' | 'para'> = {}) {
    const dono = extra.lojaId && empresa(loja(extra.lojaId)?.empresaId ?? '')?.dono
    const quem = rota.value.path.startsWith('/admin') ? dados.value.administradores[0]!.nome : membro.value?.nome ?? (dono || 'Sistema')
    const quando = `hoje, ${new Date().toLocaleTimeString('pt-BR', { hour: '2-digit', minute: '2-digit' })}`
    dados.value.auditoria.unshift({ id: novoId('r'), quando, quem, acao, alvo, ...extra })
  }
  /** Registra só os campos que mudaram, com o valor anterior e o novo. */
  function registrarMudancas(alvo: string, lojaId: string, antes: Record<string, unknown>, depois: Record<string, unknown>) {
    const mostrar = (v: unknown) => v === null || v === '' ? 'vazio' : typeof v === 'object' ? JSON.stringify(v) : String(v)
    for (const campo of Object.keys(depois)) {
      if (JSON.stringify(antes[campo]) !== JSON.stringify(depois[campo]))
        registrar(`Mudou ${campo}`, alvo, { lojaId, de: mostrar(antes[campo]).slice(0, 80), para: mostrar(depois[campo]).slice(0, 80) })
    }
  }
  function notificar(destino: string, titulo: string, texto: string) {
    dados.value.notificacoes.unshift({ id: novoId('n'), destino, titulo, texto, quando: 'agora', lida: false })
  }

  function mudarSituacao(l: Loja, situacao: SituacaoLoja) {
    registrar('Mudou a situação', l.nome, { lojaId: l.id, de: nomesSituacaoLoja[l.situacao], para: nomesSituacaoLoja[situacao] })
    l.situacao = situacao
    notificar(l.id, `Loja: ${nomesSituacaoLoja[situacao].toLowerCase()}`, `A situação da ${l.nome} mudou para "${nomesSituacaoLoja[situacao]}".`)
    avisar(`${l.nome}: ${nomesSituacaoLoja[situacao].toLowerCase()}`)
  }
  function mudarPlano(l: Loja, planoId: string) {
    const de = plano(l.licenca.planoId)?.nome
    const para = plano(planoId)?.nome
    l.licenca.planoId = planoId
    registrar('Mudou o plano', l.nome, { lojaId: l.id, de, para })
    if (dados.value.configuracoes.avisoPlano) notificar(l.id, 'Plano alterado', `O plano passou de ${de} para ${para}.`)
    avisar(`${l.nome} agora está no plano ${para}`)
  }
  function renovar(l: Loja, dias = 30) {
    l.licenca.diasRestantes = Math.max(0, l.licenca.diasRestantes) + dias
    registrar('Renovou a licença', l.nome, { lojaId: l.id, para: `mais ${dias} dias` })
    avisar(`Licença da ${l.nome} renovada por ${dias} dias`)
  }
  function moderar(p: Produto, moderacao: Moderacao) {
    registrar(moderacao === 'aprovado' ? 'Aprovou o produto' : 'Reprovou o produto', p.nome, { lojaId: p.lojaId, de: p.moderacao, para: moderacao })
    p.moderacao = moderacao
    if (moderacao === 'reprovado' && dados.value.configuracoes.avisoReprovacao)
      notificar(p.lojaId, 'Produto reprovado', `${p.nome} saiu da vitrine. Revise o cadastro e publique de novo.`)
    avisar(moderacao === 'aprovado' ? 'Produto aprovado' : 'Produto reprovado e fora da vitrine')
  }

  /** Publica se houver espaço na licença. Devolve se deu certo. */
  function publicar(p: Produto, valor: boolean) {
    const l = loja(p.lojaId)!
    if (valor && !p.publicado && uso(l).publicados >= uso(l).limiteProdutos) {
      avisar('Limite de produtos publicados atingido. Despublique um ou mude de plano.')
      return false
    }
    if (valor && (dados.value.configuracoes.aprovarProdutos || p.moderacao === 'reprovado')) p.moderacao = 'pendente'
    p.publicado = valor
    registrar(valor ? 'Publicou o produto' : 'Tirou o produto da vitrine', p.nome, { lojaId: p.lojaId })
    avisar(!valor ? 'Produto fora da vitrine' : p.moderacao === 'pendente' ? 'Enviado para aprovação da plataforma' : 'Produto publicado')
    return true
  }
  function excluirProduto(p: Produto) {
    dados.value.produtos = dados.value.produtos.filter(x => x.id !== p.id)
    for (const l of dados.value.lojas) for (const c of [...l.colecoes, ...l.campanhas, ...l.promocoes, ...l.cupons]) c.produtos = c.produtos.filter(id => id !== p.id)
    for (const c of dados.value.campanhas) c.produtos = c.produtos.filter(id => id !== p.id)
    registrar('Excluiu o produto', p.nome, { lojaId: p.lojaId })
  }

  return { registrar, registrarMudancas, notificar, mudarSituacao, mudarPlano, renovar, moderar, publicar, excluirProduto }
}
