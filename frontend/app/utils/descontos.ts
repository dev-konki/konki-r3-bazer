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

/** Só os números. Vazio se não parecer um telefone com DDD. */
export function lerTelefone(texto: string) {
  const numeros = texto.replace(/\D/g, '').replace(/^55(?=\d{10,11}$)/, '')
  return /^\d{10,11}$/.test(numeros) ? numeros : ''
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
    c.limitePorPessoa ? `${contar(c.limitePorPessoa, 'uso', 'usos')} por pessoa` : '',
    `Até ${formatarData(c.fim)}`,
  ].filter(Boolean).join(' · ')
}
