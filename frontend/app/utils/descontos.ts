type Quanto = Pick<CamposRegra, 'tipo' | 'quanto'>

export function comDesconto(centavos: number, d: Quanto) {
  return d.tipo === 'percentual' ? Math.round(centavos * (100 - d.quanto) / 100) : Math.max(0, centavos - d.quanto)
}

export function descreverDesconto(d: Quanto) {
  return `${d.tipo === 'percentual' ? `${d.quanto}%` : formatarPreco(d.quanto)} de desconto`
}

export function descreverAlcance(d: { alcance: CamposRegra['alcance'], onde: string[] }) {
  if (d.alcance === 'loja') return 'Loja toda'
  if (d.alcance === 'produtos') return 'Produtos específicos'
  return d.onde.join(', ') || 'As categorias escolhidas não existem mais'
}

export const situacoesDosDescontos: Record<PromocaoGerida['situacao'] | CupomGerido['situacao'], string> = {
  noAr: 'No ar', agendada: 'Agendada', pausada: 'Pausada', encerrada: 'Encerrada',
  valendo: 'Valendo', agendado: 'Agendado', pausado: 'Pausado', esgotado: 'Esgotado', encerrado: 'Encerrado',
}

/** Tudo o que limita o cupom, em uma linha. */
export function condicoesCupom(c: Omit<CupomPublico, 'codigo' | 'tipo' | 'quanto'>) {
  return [
    c.minimoCentavos && `Compras a partir de ${formatarPreco(c.minimoCentavos)}`,
    c.alcance !== 'loja' && descreverAlcance(c),
    !c.comPromocao && 'Não vale para produtos em promoção',
    c.limitePorPessoa && `${contar(c.limitePorPessoa, 'uso', 'usos')} por pessoa`,
    `Até ${formatarData(c.fim)}`,
  ].filter(Boolean).join(' · ')
}
