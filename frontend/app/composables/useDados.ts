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
    lojaVisivel, lojasVisiveis,
    produtosDaLoja, limite, temRecurso, uso,
  }
}
