export function comDesconto(centavos: number, d: Desconto) {
  return d.tipo === 'percentual' ? Math.round(centavos * (100 - d.quanto) / 100) : Math.max(0, centavos - d.quanto)
}

export function descreverDesconto(d: Desconto) {
  return `${d.tipo === 'percentual' ? `${d.quanto}%` : formatarPreco(d.quanto)} de desconto`
}

/** "Verão 10" vira "VERAO10". */
export function lerCodigo(texto: string) {
  return criarSlug(texto).replace(/-/g, '').toUpperCase()
}

export function situacaoCupom(c: Cupom) {
  if (c.limiteUsos !== null && c.usos >= c.limiteUsos) return 'Esgotado'
  return { 'No ar': 'Valendo', 'Agendada': 'Agendado', 'Pausada': 'Pausado', 'Encerrada': 'Vencido' }[situacaoPeriodo(c)]
}

export function condicoesCupom(c: Cupom, alcance: string) {
  return [
    c.minimoCentavos ? `Compras a partir de ${formatarPreco(c.minimoCentavos)}` : '',
    c.alcance === 'loja' ? '' : alcance,
    c.comPromocao ? '' : 'Não soma com promoções',
    `Até ${formatarData(c.fim)}`,
  ].filter(Boolean).join(' · ')
}
