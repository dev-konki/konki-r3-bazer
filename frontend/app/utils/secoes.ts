export interface Secao {
  nome: string
  para: string
  permissao?: Permissao
  recurso?: string
  /** Já usa a API. As outras são protótipo: ver PROTOTIPO em nuxt.config.ts. */
  pronta?: boolean
}
export interface GrupoSecoes { nome: string, itens: Secao[] }

/** O slug é também o id das lojas fictícias. */
export function secoesDaLoja(slug: string): GrupoSecoes[] {
  const b = `/painel/${slug}`
  return [
    { nome: 'Catálogo', itens: [
      { nome: 'Produtos', para: `${b}/produtos`, permissao: 'produtos.editar', pronta: true },
      { nome: 'Coleções', para: `${b}/colecoes`, permissao: 'produtos.editar', pronta: true },
      { nome: 'Imagens', para: `${b}/imagens`, permissao: 'produtos.editar' },
      { nome: 'Importar e exportar', para: `${b}/importar`, permissao: 'produtos.editar', recurso: 'importacao' },
    ] },
    { nome: 'Vitrine', itens: [
      { nome: 'Dados da loja', para: `${b}/dados`, permissao: 'loja.editar', pronta: true },
      { nome: 'Banners', para: `${b}/banners`, permissao: 'loja.editar', pronta: true },
      { nome: 'Campanhas', para: `${b}/campanhas`, permissao: 'produtos.publicar', pronta: true },
      { nome: 'Promoções', para: `${b}/promocoes`, permissao: 'descontos.gerenciar', pronta: true },
      { nome: 'Cupons', para: `${b}/cupons`, pronta: true },
      { nome: 'Publicação', para: `${b}/publicacao`, permissao: 'loja.editar', pronta: true },
      { nome: 'Estatísticas', para: `${b}/estatisticas`, permissao: 'relatorios.ver', pronta: true },
    ] },
    { nome: 'Conta', itens: [
      { nome: 'Equipe', para: `${b}/equipe`, permissao: 'equipe.gerenciar', pronta: true },
      { nome: 'Plano', para: `${b}/plano`, permissao: 'loja.editar', pronta: true },
      { nome: 'Faturas', para: `${b}/faturas`, permissao: 'loja.editar', pronta: true },
      { nome: 'Avisos', para: `${b}/avisos`, pronta: true },
      { nome: 'Moderação', para: `${b}/moderacao`, pronta: true },
      { nome: 'Suporte', para: `${b}/suporte` },
    ] },
  ]
}

/** Quem só modera não vê o que é da administração. */
export function secoesDaModeracao(admin: boolean): GrupoSecoes[] {
  return [
    { nome: 'Casos', itens: [
      { nome: 'Fila', para: '/moderacao/fila', pronta: true },
      { nome: 'Meus casos', para: '/moderacao/meus', pronta: true },
      ...(admin ? [{ nome: 'Encaminhados', para: '/moderacao/encaminhados', pronta: true }] : []),
      { nome: 'Em andamento', para: '/moderacao/andamento', pronta: true },
      { nome: 'Encerrados', para: '/moderacao/encerrados', pronta: true },
    ] },
    { nome: 'Vitrine', itens: [{ nome: 'Conferir produtos', para: '/moderacao/conferir', pronta: true }] },
    ...(admin ? [{ nome: 'Administração', itens: [{ nome: 'Equipe', para: '/moderacao/equipe', pronta: true }] }] : []),
  ]
}

export const secoesDoAdmin: GrupoSecoes[] = [
  { nome: 'Operação', itens: [
    { nome: 'Resumo', para: '/admin/resumo' },
    { nome: 'Lojas', para: '/admin/lojas', pronta: true },
    { nome: 'Clientes', para: '/admin/clientes', pronta: true },
    { nome: 'Lojistas', para: '/admin/lojistas', pronta: true },
    { nome: 'Usuários', para: '/admin/usuarios' },
    { nome: 'Produtos', para: '/admin/produtos' },
    { nome: 'Moderação', para: '/moderacao', pronta: true },
    { nome: 'Suporte', para: '/admin/suporte' },
  ] },
  { nome: 'Comercial', itens: [
    { nome: 'Planos', para: '/admin/planos', pronta: true },
    { nome: 'Licenças', para: '/admin/licencas', pronta: true },
    { nome: 'Faturas', para: '/admin/faturas', pronta: true },
    { nome: 'Funcionalidades', para: '/admin/funcionalidades' },
    { nome: 'Campanhas', para: '/admin/campanhas', pronta: true },
    { nome: 'Promoções e cupons', para: '/admin/descontos', pronta: true },
    { nome: 'Relatórios', para: '/admin/relatorios', pronta: true },
  ] },
  { nome: 'Sistema', itens: [
    { nome: 'Categorias e tags', para: '/admin/categorias', pronta: true },
    { nome: 'Auditoria', para: '/admin/auditoria', pronta: true },
    { nome: 'Configurações', para: '/admin/configuracoes', pronta: true },
  ] },
]
