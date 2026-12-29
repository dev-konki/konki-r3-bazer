/** Os mesmos de backend/internal/auditoria. Um teste de lá confere se todos, e todas as ações, têm texto aqui. */
export const assuntosDaAuditoria: Record<string, string> = {
  produtos: 'Produtos',
  lojas: 'Lojas e empresas',
  pessoas: 'Pessoas e acessos',
  licencas: 'Licenças, planos e faturas',
  descontos: 'Promoções e cupons',
  divulgacao: 'Campanhas, coleções e banners',
  categorias: 'Categorias e tags',
  moderacao: 'Moderação',
  configuracoes: 'Configurações',
}

const acoes: Record<string, string> = {
  'banner.criou': 'Criou o banner',
  'banner.mudou': 'Mudou o banner',
  'banner.excluiu': 'Excluiu o banner',
  'campanha.criou': 'Criou a campanha',
  'campanha.mudou': 'Mudou a campanha',
  'campanha.excluiu': 'Excluiu a campanha',
  'campanha.indicou': 'Indicou produtos para a campanha',
  'categoria.criou': 'Criou a categoria',
  'categoria.mudou': 'Mudou a categoria',
  'categoria.excluiu': 'Excluiu a categoria',
  'categoria.ordenou': 'Mudou a ordem das categorias',
  'subcategoria.criou': 'Criou a subcategoria',
  'subcategoria.mudou': 'Mudou a subcategoria',
  'subcategoria.excluiu': 'Excluiu a subcategoria',
  'tag.sugeriu': 'Sugeriu a tag',
  'tag.esqueceu': 'Tirou a tag das sugestões',
  'cliente.mudou_bloqueio': 'Mudou o bloqueio do cliente',
  'cliente.excluiu': 'Excluiu a conta de um cliente',
  'cliente.excluiu_a_conta': 'Excluiu a própria conta',
  'colecao.criou': 'Criou a coleção',
  'colecao.mudou': 'Mudou a coleção',
  'colecao.excluiu': 'Excluiu a coleção',
  'configuracao.mudou': 'Mudou as configurações',
  'cupom.criou': 'Criou o cupom',
  'cupom.mudou': 'Mudou o cupom',
  'cupom.excluiu': 'Excluiu o cupom',
  'cupom.aceitou': 'Aceitou o cupom da plataforma',
  'cupom.recusou': 'Recusou o cupom da plataforma',
  'cupom.usou': 'Registrou o uso do cupom',
  'empresa.criou': 'Cadastrou a empresa',
  'empresa.trocou_dono': 'Trocou o dono da empresa',
  'empresa.reenviou_convite': 'Reenviou o convite do dono da empresa',
  'empresa.copiou': 'Baixou a cópia dos dados da empresa',
  'empresa.excluiu': 'Excluiu uma empresa',
  'equipe.convidou': 'Convidou para a equipe',
  'equipe.mudou': 'Mudou o acesso de',
  'equipe.removeu': 'Removeu da equipe',
  'equipe.reenviou_convite': 'Reenviou o convite de',
  'licenca.contratou': 'Contratou a licença',
  'licenca.renovou': 'Renovou a licença',
  'licenca.mudou': 'Mudou a licença',
  'licenca.desfez': 'Desfez a licença',
  'fatura.emitiu': 'Emitiu a fatura',
  'fatura.mudou': 'Mudou a fatura',
  'fatura.pagou': 'Registrou o pagamento da fatura',
  'fatura.reabriu': 'Desfez o pagamento da fatura',
  'fatura.cancelou': 'Cancelou a fatura',
  'fatura.pendencia': 'Pôs em pendências um pagamento online da fatura',
  'fatura.resolveu': 'Resolveu a pendência de um pagamento online da fatura',
  'plano.criou': 'Criou o plano',
  'plano.mudou': 'Mudou o plano',
  'loja.criou': 'Cadastrou a loja',
  'loja.mudou': 'Mudou a loja',
  'loja.mudou_dados': 'Mudou os dados da loja',
  'loja.mudou_exibicao': 'Mudou o que aparece da loja',
  'loja.mudou_fotos': 'Mudou as fotos da loja',
  'loja.mudou_logo': 'Mudou o logotipo da loja',
  'lojista.excluiu': 'Excluiu a conta de um lojista',
  'moderador.adicionou': 'Pôs na equipe de moderação',
  'moderador.removeu': 'Tirou da equipe de moderação',
  'moderador.reenviou_convite': 'Reenviou o convite de moderação de',
  'moderacao.conferiu': 'Conferiu o produto',
  'produto.criou': 'Cadastrou o produto',
  'produto.mudou': 'Mudou o produto',
  'produto.excluiu': 'Excluiu o produto',
  'produto.publicou': 'Publicou o produto',
  'produto.renovou': 'Renovou o produto na vitrine',
  'produto.tirou_da_vitrine': 'Tirou da vitrine o produto',
  'produto.saiu_pelo_plano': 'Tirou da vitrine, pelo limite do plano, o produto',
  'produto.adicionou_foto': 'Adicionou uma foto ao produto',
  'produto.arrumou_fotos': 'Arrumou as fotos do produto',
  'produto.tirou_foto': 'Tirou uma foto do produto',
  'promocao.criou': 'Criou a promoção',
  'promocao.mudou': 'Mudou a promoção',
  'promocao.excluiu': 'Excluiu a promoção',
  'vitrine.escolheu': 'Escolheu os produtos que ficam no plano',
}

export function acaoDaAuditoria(acao: string) {
  const feito = acoes[acao] ?? feitosNosCasos[acao.replace('moderacao.', '') as EventoDoCaso['tipo']]
  return feito ? feito.charAt(0).toUpperCase() + feito.slice(1) : acao
}

export function autorNaAuditoria(r: RegistroDaAuditoria) {
  return r.autor?.nome ?? (r.autorExcluido ? 'Conta excluída' : r.acao === 'cliente.excluiu_a_conta' ? 'O próprio cliente' : 'O sistema')
}

const campos: Record<string, string> = {
  aceitaCupom: 'Aceita cupom', aceitaPromocao: 'Aceita promoção', alcance: 'Vale para', ativa: 'Ativa', ativo: 'Ativo', bairro: 'Bairro', bloqueado: 'Bloqueado',
  caracteristicas: 'Características', cargo: 'Cargo', categoriaId: 'Categoria', categorias: 'Categorias', chave: 'Tag', cidade: 'Cidade', cnpj: 'CNPJ', codigo: 'Código',
  comoPagar: 'Como pagar', comPromocao: 'Vale com promoção', cor: 'Cor', descontoCentavos: 'Desconto', descricao: 'Descrição', diasFatura: 'Dias entre a fatura e o fim da licença', diasPublicacao: 'Dias na vitrine', diasTolerancia: 'Dias de tolerância',
  disponivel: 'Disponível', donoId: 'Dono', emailAtendimento: 'E-mail de atendimento', emailDenuncias: 'E-mail para denúncias', emailPrivacidade: 'E-mail para privacidade',
  empresaId: 'Empresa', endereco: 'Endereço', espaco: 'Espaço', exibir: 'Aparece no site', fim: 'Fim', forma: 'Forma', gateway: 'Pago online por', ids: 'Ordem', imagem: 'Imagem', inicio: 'Início', instagram: 'Instagram',
  lancamento: 'Lançamento', limiteBanners: 'Limite de banners', limiteCampanhas: 'Limite de campanhas', limiteColecoes: 'Limite de coleções', limiteCupons: 'Limite de cupons',
  limitePorPessoa: 'Usos por pessoa', limiteProdutos: 'Limite de produtos', limitePromocoes: 'Limite de promoções', limiteUsos: 'Limite de usos', limiteUsuarios: 'Limite de usuários',
  logo: 'Logotipo', lojas: 'Lojas', marca: 'Marca', motivo: 'Motivo', maximoPorLoja: 'Máximo por loja', minimoCentavos: 'Compra mínima', nome: 'Nome', ocultos: 'Escondido', opcao: 'Opção', pagoEm: 'Pago em',
  periodoMeses: 'Período', permissoes: 'Permissões', pessoas: 'Contas', plano: 'Plano', precoCentavos: 'Preço', produtos: 'Produtos', publica: 'Aparece no site',
  publicadoAte: 'Na vitrine até', publico: 'Aparece no site', quanto: 'Desconto', razaoSocial: 'Razão social', referencia: 'Referência', segmento: 'Segmento', site: 'Site',
  slug: 'Endereço da página', subcategoriaId: 'Subcategoria', subcategorias: 'Subcategorias', tags: 'Tags', telefone: 'Telefone', texto: 'Texto', tipo: 'Tipo', titulo: 'Título',
  uf: 'UF', valorCentavos: 'Valor', variacoes: 'Variações', vencimento: 'Vencimento', whatsapp: 'WhatsApp',
}
/** Não dizem nada a quem lê. */
const calados = ['id', 'arquivo']

const nomesDeValores: Record<string, Record<string, string>> = {
  alcance: { loja: 'a loja toda', categorias: 'categorias escolhidas', produtos: 'produtos escolhidos' },
  tipo: { percentual: 'porcentagem', valor: 'valor em reais' },
  espaco: nomesEspacos,
  forma: formasDePagamento,
  gateway: { asaas: nomeDoGateway('asaas') },
  motivo: Object.fromEntries(Object.entries(pendenciasDePagamento).map(([motivo, { titulo }]) => [motivo, titulo])),
  ocultos: { precos: 'preços', whatsapp: 'WhatsApp', telefone: 'telefone', instagram: 'Instagram', site: 'site', endereco: 'endereço' },
  permissoes: nomesPermissoes,
}
const semValor: Record<string, string> = { precoCentavos: 'sem preço', minimoCentavos: 'sem mínimo', limiteUsos: 'sem limite', limitePorPessoa: 'sem limite' }
const codigo = /^[0-9a-f]{8}(-[0-9a-f]{4}){3}-[0-9a-f]{12}$/

type Objeto = Record<string, unknown>
const ehObjeto = (v: unknown): v is Objeto => typeof v === 'object' && v !== null && !Array.isArray(v)

function emTexto(campo: string, v: unknown, dono: Objeto, nomes: Record<string, string>): string {
  if (v === null || v === '' || Array.isArray(v) && !v.length) return semValor[campo] ?? 'vazio'
  if (typeof v === 'boolean') return v ? 'sim' : 'não'
  if (typeof v === 'number') {
    if (campo.endsWith('Centavos') || campo === 'quanto' && dono.tipo === 'valor') return formatarPreco(v)
    if (campo === 'quanto' && dono.tipo === 'percentual') return `${v}%`
    return campo === 'periodoMeses' ? contar(v, 'mês', 'meses') : formatarNumero(v)
  }
  if (typeof v === 'string') {
    if (codigo.test(v)) return nomes[v] ?? 'item excluído'
    if (/^\d{4}-\d{2}-\d{2}$/.test(v)) return formatarData(v)
    if (campo === 'cnpj') return formatarCnpj(v)
    return nomesDeValores[campo]?.[v] ?? v
  }
  if (Array.isArray(v)) return v.map(x => emTexto(campo, x, dono, nomes)).join(', ')
  const { nome, valor, valores } = v as { nome?: string, valor?: string, valores?: string[] }
  return nome ? `${nome}: ${valor ?? valores?.join(', ') ?? ''}` : JSON.stringify(v)
}

/** O que mudou, só com os campos diferentes. Num cadastro ou exclusão, só os preenchidos. */
export function mudancasNaAuditoria(r: RegistroDaAuditoria, nomes: Record<string, string>): MudancaNaAuditoria[] {
  const { de, para } = r.dados
  // As fotos são gravadas como lista, sem nome de campo.
  if (Array.isArray(de) || Array.isArray(para)) {
    const [antes, depois] = [de, para].map(l => contar(Array.isArray(l) ? l.length : 0, 'foto', 'fotos'))
    return antes === depois ? [] : [{ campo: 'Fotos', de: antes!, para: depois! }]
  }
  const [antes, depois] = [de, para].map(x => ehObjeto(x) ? x : {}) as [Objeto, Objeto]
  const mudanca = ehObjeto(de) && ehObjeto(para)
  return [...new Set([...Object.keys(antes), ...Object.keys(depois)])].filter(c => !calados.includes(c)).flatMap((c) => {
    const [a, b] = [antes, depois].map((dono) => {
      if (!(c in dono)) return null
      const v = dono[c]
      // Só a chave do arquivo: não há o que mostrar além de que existe.
      if ((c === 'imagem' || c === 'logo') && v) return !antes[c] || !depois[c] ? 'enviada' : dono === antes ? 'a anterior' : 'uma nova'
      const texto = emTexto(c, v, dono, nomes)
      return !mudanca && (v === null || v === '' || Array.isArray(v) && !v.length) ? null : texto
    }) as [string | null, string | null]
    // O nome do item já está no título.
    const repetido = (a === null || b === null) && (a ?? b) === r.alvo
    return a === b || repetido ? [] : [{ campo: campos[c] ?? c, de: a, para: b }]
  })
}
