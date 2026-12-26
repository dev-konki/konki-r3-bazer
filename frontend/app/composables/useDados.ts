import { dadosIniciais, type Dados } from '~/mocks/dados'

let contador = 0
export function novoId(prefixo: string) {
  return `${prefixo}${Date.now().toString(36)}${contador++}`
}

/** Estado do protótipo. As alterações valem até recarregar a página. */
export function useDados() {
  const dados = useState<Dados>('dados', () => structuredClone(dadosIniciais))

  const loja = (id: string) => dados.value.lojas.find(l => l.id === id)
  const produto = (id: string) => dados.value.produtos.find(p => p.id === id)
  const empresa = (id: string) => dados.value.empresas.find(e => e.id === id)
  const plano = (id: string) => dados.value.planos.find(p => p.id === id)
  const categoriaDe = (subcategoriaId: string) =>
    dados.value.categorias.find(c => c.subcategorias.some(s => s.id === subcategoriaId))
  const subcategoria = (id: string) =>
    categoriaDe(id)?.subcategorias.find(s => s.id === id)

  const categoriasAtivas = computed(() => dados.value.categorias.filter(c => c.ativa))
  const lojaVisivel = (l: Loja) =>
    l.situacao === 'ativa' && l.exibir && !['vencida', 'suspensa'].includes(situacaoLicenca(l.licenca))
  const lojasVisiveis = computed(() => dados.value.lojas.filter(lojaVisivel))
  const produtosVisiveis = computed(() => {
    const ids = new Set(lojasVisiveis.value.map(l => l.id))
    return dados.value.produtos
      .filter(p => p.publicado && p.disponibilidade !== 'oculto' && p.moderacao === 'aprovado'
        && ids.has(p.lojaId) && categoriaDe(p.subcategoriaId)?.ativa)
      .sort((a, b) => a.ordem - b.ordem)
  })
  /** Preço que o consumidor vê. Nulo vira "Consulte". */
  const precoPublico = (p: Produto) => {
    if (p.disponibilidade === 'consulta' || !loja(p.lojaId)?.publico.precos || p.precoCentavos === null) return null
    const promocao = promocaoDe(p)
    return promocao ? comDesconto(p.precoCentavos, promocao.desconto) : p.precoCentavos
  }
  function valeNoProduto(r: RegraDesconto, p: Produto) {
    if (r.alcance === 'produtos') return r.produtos.includes(p.id)
    return r.alcance === 'loja' || r.subcategorias.includes(p.subcategoriaId) || r.categorias.includes(categoriaDe(p.subcategoriaId)?.id ?? '')
  }
  /** A escolha do produto vale mais que a da promoção. */
  const entraNaPromocao = (r: Promocao, p: Produto) => p.aceitaPromocao && p.precoCentavos !== null && valeNoProduto(r, p)
  function descreverAlcance(r: RegraDesconto) {
    if (r.alcance === 'loja') return 'Loja toda'
    if (r.alcance === 'produtos') return 'Produtos selecionados'
    return dados.value.categorias.flatMap(c => r.categorias.includes(c.id)
      ? c.nome
      : c.subcategorias.filter(s => r.subcategorias.includes(s.id)).map(s => `${c.nome}: ${s.nome}`)).join(', ')
  }
  /** Promoção que vale agora para o produto. Havendo mais de uma, a de menor preço. */
  function promocaoDe(p: Produto): Promocao | undefined {
    const l = loja(p.lojaId)
    const preco = p.precoCentavos
    if (!l || preco === null || !temRecurso(l, 'promocoes')) return undefined
    return l.promocoes
      .filter(x => situacaoPeriodo(x) === 'No ar' && entraNaPromocao(x, p) && comDesconto(preco, x.desconto) > 0)
      .sort((a, b) => comDesconto(preco, a.desconto) - comDesconto(preco, b.desconto))[0]
  }
  /** Preço antes da promoção. Nulo quando não há promoção à vista. */
  const precoAntes = (p: Produto) => precoPublico(p) !== null && promocaoDe(p) ? p.precoCentavos : null
  /** Os próprios e os da plataforma de que a loja participa. */
  const cuponsDaLoja = (l: Loja): (Cupom | CupomSite)[] =>
    temRecurso(l, 'cupons') ? [...l.cupons, ...dados.value.cupons.filter(c => c.lojas.includes(l.id))] : []
  const cuponsPublicos = (l: Loja) =>
    cuponsDaLoja(l).filter(c => c.publico && situacaoCupom(c) === 'Valendo')
  const acharCupom = (l: Loja, codigo: string) =>
    cuponsDaLoja(l).find(c => c.codigo === lerCodigo(codigo))
  /** Por que o cupom não pode ser usado, ou vazio se pode. */
  function problemaCupom(c: Cupom, p?: Produto) {
    const situacao = situacaoCupom(c)
    if (situacao === 'Agendado') return `Este cupom começa a valer em ${formatarData(c.inicio)}.`
    if (situacao !== 'Valendo') return `Cupom ${situacao.toLowerCase()}.`
    if (p && !p.aceitaCupom) return 'Este produto não aceita cupons.'
    if (p && !valeNoProduto(c, p)) return 'Este cupom não vale para este produto.'
    if (p && !c.comPromocao && promocaoDe(p)) return 'Este cupom não soma com a promoção deste produto.'
    return ''
  }
  const ehNovidade = (p: Produto) => p.criadoHaDias <= dados.value.configuracoes.diasNovidade
  const produtosDaCampanha = (c: Campanha) => produtosVisiveis.value.filter(p => c.produtos.includes(p.id))
  /** Sem produto na vitrine, a campanha não aparece. */
  const campanhaVisivel = (c: Campanha) => situacaoPeriodo(c) === 'No ar' && produtosDaCampanha(c).length > 0
  /** Campanhas do site. */
  const campanhasDe = (espaco: CampanhaSite['espaco']) =>
    dados.value.campanhas.filter(c => c.espaco === espaco && campanhaVisivel(c))
  /** Campanhas da própria loja. Aparecem só na página dela. */
  const campanhasDaLoja = (l: Loja) => temRecurso(l, 'campanhas') ? l.campanhas.filter(campanhaVisivel) : []
  const avaliacoesDe = (lojaId: string) => dados.value.avaliacoes.filter(a => a.lojaId === lojaId && a.visivel)
  const nota = (lojaId: string) => {
    const l = avaliacoesDe(lojaId)
    return l.length ? l.reduce((s, a) => s + a.nota, 0) / l.length : null
  }

  const produtosDaLoja = (lojaId: string) =>
    dados.value.produtos.filter(p => p.lojaId === lojaId).sort((a, b) => a.ordem - b.ordem)

  /** Limite da loja: a exceção dela, se houver, ou o do plano. */
  const limite = (l: Loja, qual: Limite) => l.licenca.limites[qual] ?? plano(l.licenca.planoId)?.limites[qual] ?? 0
  /** Um recurso desligado na plataforma não abre para ninguém. Depois valem a exceção da loja e o plano. */
  const temRecurso = (l: Loja, id: string) => {
    const estado = dados.value.recursos.find(r => r.id === id)?.estado
    if (!estado || estado === 'desligado' || estado === 'descontinuado') return false
    return l.licenca.recursos[id] ?? (estado === 'ativo' && !!plano(l.licenca.planoId)?.recursos.includes(id))
  }
  /** Campanhas, promoções e cupons próprios. Os encerrados não ocupam o limite. */
  const emUso = (l: Loja, qual: 'campanhas' | 'promocoes' | 'cupons') => l[qual].filter(x => situacaoPeriodo(x) !== 'Encerrada').length
  /** Criar, ou reabrir um encerrado, passaria do limite do plano? */
  const semVaga = (l: Loja, qual: 'campanhas' | 'promocoes' | 'cupons', novo: { inicio: string, fim: string, ativa: boolean }, atual?: typeof novo) =>
    (!atual || situacaoPeriodo(atual) === 'Encerrada') && situacaoPeriodo(novo) !== 'Encerrada' && emUso(l, qual) >= limite(l, qual)
  const armazenamentoMb = (lojaId: string) =>
    Math.round(produtosDaLoja(lojaId).flatMap(p => p.fotos).reduce((s, f) => s + f.tamanhoKb, 0) / 102.4) / 10
  const uso = (l: Loja) => ({
    publicados: produtosDaLoja(l.id).filter(p => p.publicado).length,
    limiteProdutos: limite(l, 'produtos'),
    usuarios: l.equipe.length,
    limiteUsuarios: limite(l, 'usuarios'),
    armazenamento: armazenamentoMb(l.id),
    limiteArmazenamento: limite(l, 'armazenamentoMb'),
  })

  return {
    dados, loja, produto, empresa, plano, categoriaDe, subcategoria, categoriasAtivas,
    lojaVisivel, lojasVisiveis, produtosVisiveis, precoPublico, precoAntes, promocaoDe, valeNoProduto, entraNaPromocao, descreverAlcance, cuponsDaLoja, cuponsPublicos, acharCupom, problemaCupom, ehNovidade, produtosDaCampanha, campanhasDe, campanhasDaLoja, avaliacoesDe, nota,
    produtosDaLoja, limite, temRecurso, uso, emUso, semVaga,
  }
}
