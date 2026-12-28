/** Situação do produto na vitrine, em palavras. */
export function situacaoNaVitrine(p: SituacaoVitrine) {
  if (p.retirado) return 'Fora da vitrine pela moderação'
  if (p.diasRestantes === null) return 'Rascunho'
  if (p.diasRestantes < 0) return 'Prazo encerrado'
  return p.diasRestantes === 0 ? 'Último dia na vitrine' : `Na vitrine por mais ${contar(p.diasRestantes, 'dia', 'dias')}`
}

/** O que aconteceu com os produtos pedidos, com o motivo dos que ficaram. */
export function resumoPublicacao(r: ResultadoPublicacao) {
  return [
    r.publicados && contar(r.publicados, 'produto publicado', 'produtos publicados'),
    r.renovados && contar(r.renovados, 'produto renovado', 'produtos renovados'),
    r.semFoto && `${contar(r.semFoto, 'produto precisa', 'produtos precisam')} de uma foto`,
    r.retirados && `${contar(r.retirados, 'produto foi retirado', 'produtos foram retirados')} pela moderação`,
    r.semVaga && `${contar(r.semVaga, 'produto não coube', 'produtos não couberam')} no limite do plano`,
    r.cedo && `${contar(r.cedo, 'produto já está', 'produtos já estão')} na vitrine, e a renovação abre nos últimos 7 dias`,
  ].filter(Boolean).join('. ')
}
