const moeda = new Intl.NumberFormat('pt-BR', { style: 'currency', currency: 'BRL' })
const numero = new Intl.NumberFormat('pt-BR')

export function formatarPreco(centavos: number) {
  return moeda.format(centavos / 100)
}

export function formatarNumero(n: number) {
  return numero.format(n)
}

/** Converte "1.089,90" em centavos. Vazio vira nulo; valor inválido, NaN. */
export function lerPreco(texto: string) {
  // "99.90" também é decimal. Em "1.500", o ponto separa os milhares.
  const limpo = texto.trim().replace(/^(\d+)\.(\d{1,2})$/, '$1,$2').replace(/\./g, '').replace(',', '.')
  if (limpo === '') return null
  const centavos = Math.round(Number(limpo) * 100)
  return centavos >= 0 ? centavos : NaN
}

/** Preço para edição em campo de texto. */
export function escreverPreco(centavos: number | null) {
  return centavos === null ? '' : (centavos / 100).toFixed(2).replace('.', ',')
}

export function contar(n: number, singular: string, plural: string) {
  return `${formatarNumero(n)} ${n === 1 ? singular : plural}`
}

export function haDias(n: number) {
  return n === 0 ? 'hoje' : `há ${contar(n, 'dia', 'dias')}`
}

/** Data de hoje, como 2026-12-31, no fuso da plataforma. */
export function hojeNoBrasil() {
  return new Date().toLocaleDateString('sv-SE', { timeZone: 'America/Sao_Paulo' })
}

export function maisDias(iso: string, n: number) {
  const d = new Date(`${iso}T00:00:00Z`)
  d.setUTCDate(d.getUTCDate() + n)
  return d.toISOString().slice(0, 10)
}

/** "2026-12-24" vira "24/12/2026". */
export function formatarData(iso: string) {
  return iso.split('-').reverse().join('/')
}

export function semAcento(texto: string) {
  return texto.normalize('NFD').replace(/[\u0300-\u036f]/g, '').toLowerCase()
}

export function criarSlug(texto: string) {
  return semAcento(texto).replace(/[^a-z0-9]+/g, '-').replace(/^-|-$/g, '')
}

/** Separa por vírgula, sem vazios nem repetições. */
export function lerLista(texto: string) {
  return [...new Set(texto.split(',').map(t => t.trim()).filter(Boolean))]
}

export type SituacaoLicenca = 'vigente' | 'tolerancia' | 'vencida' | 'suspensa'

export function situacaoLicenca(l: Pick<Licenca, 'diasRestantes' | 'diasTolerancia' | 'suspensa'>): SituacaoLicenca {
  if (l.suspensa) return 'suspensa'
  if (l.diasRestantes >= 0) return 'vigente'
  return -l.diasRestantes <= l.diasTolerancia ? 'tolerancia' : 'vencida'
}

export const nomesPermissoes: Record<Permissao, string> = {
  'produtos.editar': 'Editar produtos',
  'produtos.publicar': 'Publicar produtos',
  'loja.editar': 'Editar dados da loja',
  'descontos.gerenciar': 'Criar promoções e cupons',
  'equipe.gerenciar': 'Gerenciar equipe',
  'relatorios.ver': 'Ver relatórios',
}

export const perfisEquipe: Record<string, Permissao[]> = {
  'Administrador da loja': ['produtos.editar', 'produtos.publicar', 'loja.editar', 'descontos.gerenciar', 'equipe.gerenciar', 'relatorios.ver'],
  'Editor de catálogo': ['produtos.editar', 'produtos.publicar'],
  'Visualizador de relatórios': ['relatorios.ver'],
}

export const nomesDisponibilidade: Record<Disponibilidade, string> = {
  disponivel: 'Disponível',
  indisponivel: 'Indisponível',
  consulta: 'Sob consulta',
  oculto: 'Oculto por enquanto',
}

export const nomesLimites: Record<Limite, string> = {
  produtos: 'Produtos publicados',
  usuarios: 'Usuários da equipe',
  imagens: 'Imagens por produto',
  armazenamentoMb: 'Armazenamento (MB)',
  lojas: 'Lojas por empresa',
  categorias: 'Categorias personalizadas',
  importacao: 'Linhas por importação',
  colecoes: 'Coleções',
  campanhas: 'Campanhas da loja',
  promocoes: 'Promoções',
  cupons: 'Cupons',
}

export const nomesSituacaoLoja: Record<SituacaoLoja, string> = {
  pendente: 'Aguardando aprovação',
  ativa: 'Ativa',
  suspensa: 'Suspensa',
  bloqueada: 'Bloqueada',
  reprovada: 'Reprovada',
}

export function situacaoPeriodo(c: Pick<Campanha, 'inicio' | 'fim' | 'ativa'>) {
  const hoje = new Date().toISOString().slice(0, 10)
  if (c.fim < hoje) return 'Encerrada'
  if (!c.ativa) return 'Pausada'
  return c.inicio > hoje ? 'Agendada' : 'No ar'
}

export const nomesEspacos: Record<CampanhaSite['espaco'], string> = {
  'inicio-topo': 'Início, topo',
  'inicio-meio': 'Início, meio da página',
  busca: 'Resultados da busca',
}
