export interface Secao {
  nome: string
  icone: NomeIcone
  para: string
  permissao?: Permissao
  recurso?: string
  /** A página de entrada: as outras ficam dentro do endereço dela. */
  exata?: boolean
  /** Já usa a API. As outras são protótipo: ver PROTOTIPO em nuxt.config.ts. */
  pronta?: boolean
}
export interface GrupoSecoes { nome: string, itens: Secao[] }

/** O slug é também o id das lojas fictícias. */
export function secoesDaLoja(slug: string): GrupoSecoes[] {
  const b = `/painel/${slug}`
  return [
    { nome: '', itens: [
      { nome: 'Início', icone: 'inicio', para: b, exata: true, pronta: true },
      { nome: 'Avisos', icone: 'sino', para: `${b}/avisos`, pronta: true },
    ] },
    { nome: 'Catálogo', itens: [
      { nome: 'Produtos', icone: 'roupa', para: `${b}/produtos`, permissao: 'produtos.editar', pronta: true },
      { nome: 'Coleções', icone: 'grade', para: `${b}/colecoes`, permissao: 'produtos.editar', pronta: true },
      { nome: 'Imagens', icone: 'imagem', para: `${b}/imagens`, permissao: 'produtos.editar' },
      { nome: 'Importar e exportar', icone: 'troca', para: `${b}/importar`, permissao: 'produtos.editar', recurso: 'importacao' },
    ] },
    { nome: 'Vitrine', itens: [
      { nome: 'Dados da loja', icone: 'loja', para: `${b}/dados`, permissao: 'loja.editar', pronta: true },
      { nome: 'Banners', icone: 'imagem', para: `${b}/banners`, permissao: 'loja.editar', pronta: true },
      { nome: 'Campanhas', icone: 'campanha', para: `${b}/campanhas`, permissao: 'produtos.publicar', pronta: true },
      { nome: 'Promoções', icone: 'porcento', para: `${b}/promocoes`, permissao: 'descontos.gerenciar', pronta: true },
      { nome: 'Cupons', icone: 'cupom', para: `${b}/cupons`, pronta: true },
      { nome: 'Publicação', icone: 'olho', para: `${b}/publicacao`, permissao: 'loja.editar', pronta: true },
      { nome: 'Estatísticas', icone: 'grafico', para: `${b}/estatisticas`, permissao: 'relatorios.ver', pronta: true },
    ] },
    { nome: 'Conta', itens: [
      { nome: 'Equipe', icone: 'equipe', para: `${b}/equipe`, permissao: 'equipe.gerenciar', pronta: true },
      { nome: 'Plano', icone: 'plano', para: `${b}/plano`, permissao: 'loja.editar', pronta: true },
      { nome: 'Faturas', icone: 'fatura', para: `${b}/faturas`, permissao: 'loja.editar', pronta: true },
      { nome: 'Moderação', icone: 'escudo', para: `${b}/moderacao`, pronta: true },
      { nome: 'Suporte', icone: 'ajuda', para: `${b}/suporte` },
    ] },
  ]
}

/** Quem só modera não vê o que é da administração. */
export function secoesDaModeracao(admin: boolean): GrupoSecoes[] {
  const itens = (...i: Secao[]) => i
  return [
    { nome: 'Casos', itens: [
      { nome: 'Fila', icone: 'lista', para: '/moderacao/fila', pronta: true },
      { nome: 'Meus casos', icone: 'pessoa', para: '/moderacao/meus', pronta: true },
      ...(admin ? itens({ nome: 'Encaminhados', icone: 'seta', para: '/moderacao/encaminhados', pronta: true }) : []),
      { nome: 'Em andamento', icone: 'relogio', para: '/moderacao/andamento', pronta: true },
      { nome: 'Encerrados', icone: 'certo', para: '/moderacao/encerrados', pronta: true },
    ] },
    { nome: 'Vitrine', itens: [{ nome: 'Conferir produtos', icone: 'olho', para: '/moderacao/conferir', pronta: true }] },
    ...(admin ? [{ nome: 'Administração', itens: itens({ nome: 'Equipe', icone: 'equipe', para: '/moderacao/equipe', pronta: true }) }] : []),
  ]
}

export const secoesDoAdmin: GrupoSecoes[] = [
  { nome: '', itens: [{ nome: 'Início', icone: 'inicio', para: '/admin', exata: true, pronta: true }] },
  { nome: 'Operação', itens: [
    { nome: 'Resumo', icone: 'grafico', para: '/admin/resumo' },
    { nome: 'Lojas', icone: 'loja', para: '/admin/lojas', pronta: true },
    { nome: 'Clientes', icone: 'coracao', para: '/admin/clientes', pronta: true },
    { nome: 'Lojistas', icone: 'equipe', para: '/admin/lojistas', pronta: true },
    { nome: 'Usuários', icone: 'pessoa', para: '/admin/usuarios' },
    { nome: 'Produtos', icone: 'roupa', para: '/admin/produtos' },
    { nome: 'Moderação', icone: 'escudo', para: '/moderacao', pronta: true },
    { nome: 'Suporte', icone: 'ajuda', para: '/admin/suporte' },
  ] },
  { nome: 'Comercial', itens: [
    { nome: 'Planos', icone: 'grade', para: '/admin/planos', pronta: true },
    { nome: 'Licenças', icone: 'plano', para: '/admin/licencas', pronta: true },
    { nome: 'Faturas', icone: 'fatura', para: '/admin/faturas', pronta: true },
    { nome: 'Funcionalidades', icone: 'ajustes', para: '/admin/funcionalidades' },
    { nome: 'Campanhas', icone: 'campanha', para: '/admin/campanhas', pronta: true },
    { nome: 'Promoções e cupons', icone: 'porcento', para: '/admin/descontos', pronta: true },
    { nome: 'Relatórios', icone: 'grafico', para: '/admin/relatorios', pronta: true },
  ] },
  { nome: 'Sistema', itens: [
    { nome: 'Categorias e tags', icone: 'lista', para: '/admin/categorias', pronta: true },
    { nome: 'Auditoria', icone: 'relogio', para: '/admin/auditoria', pronta: true },
    { nome: 'Configurações', icone: 'ajustes', para: '/admin/configuracoes', pronta: true },
  ] },
]
