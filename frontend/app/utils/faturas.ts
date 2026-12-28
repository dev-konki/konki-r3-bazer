export const formasDePagamento: Record<FormaDePagamento, string> = {
  pix: 'Pix', boleto: 'Boleto', transferencia: 'Transferência', cartao: 'Cartão', dinheiro: 'Dinheiro', outra: 'Outra forma',
}

/** A situação em poucas palavras, com o prazo de quem ainda não pagou. */
export function situacaoDaFatura(f: Fatura) {
  if (f.situacao === 'paga') return `Paga em ${formatarData(f.pagoEm!)} (${formasDePagamento[f.forma!]})`
  if (f.situacao === 'cancelada') return 'Cancelada'
  if (f.situacao === 'atrasada') return `Atrasada ${haDias(-f.diasParaVencer)}`
  return f.diasParaVencer ? `Vence em ${contar(f.diasParaVencer, 'dia', 'dias')}` : 'Vence hoje'
}
