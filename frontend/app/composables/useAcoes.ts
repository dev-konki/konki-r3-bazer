/** Ações do protótipo: notificações e mudanças de situação. */
export function useAcoes() {
  const { dados, loja, plano, uso } = useDados()
  const eu = useEu()
  const { avisar } = useAviso()

  function notificar(destino: string, titulo: string, texto: string) {
    dados.value.notificacoes.unshift({ id: novoId('n'), destino, titulo, texto, quando: 'agora', lida: false })
  }

  function mudarSituacao(l: Loja, situacao: SituacaoLoja) {
    l.situacao = situacao
    notificar(l.id, `Loja: ${nomesSituacaoLoja[situacao].toLowerCase()}`, `A situação da ${l.nome} mudou para "${nomesSituacaoLoja[situacao]}".`)
    avisar(`${l.nome}: ${nomesSituacaoLoja[situacao].toLowerCase()}`)
  }
  function mudarPlano(l: Loja, planoId: string) {
    const de = plano(l.licenca.planoId)?.nome
    const para = plano(planoId)?.nome
    l.licenca.planoId = planoId
    notificar(l.id, 'Plano alterado', `O plano passou de ${de} para ${para}.`)
    avisar(`${l.nome} agora está no plano ${para}`)
  }
  function renovar(l: Loja, dias = 30) {
    l.licenca.diasRestantes = Math.max(0, l.licenca.diasRestantes) + dias
    avisar(`Licença da ${l.nome} renovada por ${dias} dias`)
  }
  function moderar(p: Produto, moderacao: Moderacao) {
    p.moderacao = moderacao
    if (moderacao === 'reprovado')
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
    if (valor && p.moderacao === 'reprovado') p.moderacao = 'pendente'
    p.publicado = valor
    avisar(!valor ? 'Produto fora da vitrine' : p.moderacao === 'pendente' ? 'Enviado para aprovação da plataforma' : 'Produto publicado')
    return true
  }
  function excluirProduto(p: Produto) {
    dados.value.produtos = dados.value.produtos.filter(x => x.id !== p.id)
    for (const l of dados.value.lojas) for (const c of [...l.colecoes, ...l.campanhas, ...l.promocoes, ...l.cupons]) c.produtos = c.produtos.filter(id => id !== p.id)
  }

  return { notificar, mudarSituacao, mudarPlano, renovar, moderar, publicar, excluirProduto }
}
