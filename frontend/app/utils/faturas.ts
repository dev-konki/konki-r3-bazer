export const formasDePagamento: Record<FormaDePagamento, string> = {
  pix: 'Pix', boleto: 'Boleto', transferencia: 'Transferência', cartao: 'Cartão', dinheiro: 'Dinheiro', outra: 'Outra forma',
}

const gateways: Record<string, string> = { asaas: 'Asaas' }
export const nomeDoGateway = (gateway: string) => gateways[gateway] ?? gateway

/** O que aconteceu e o que a plataforma pode fazer. */
export const pendenciasDePagamento: Record<PendenciaDePagamento['motivo'], { titulo: string, texto: string }> = {
  sem_licenca: { titulo: 'Pagamento sem licença', texto: 'A loja pagou online, mas a fatura já não estava aberta ou a licença não pôde ser criada. Devolva o dinheiro ou, se ele vale para a loja, registre o pagamento numa fatura.' },
  valor_menor: { titulo: 'Pagamento menor que a fatura', texto: 'A licença não foi criada. Registre o pagamento à mão, se aceitar o valor, ou devolva o dinheiro.' },
  devolvida: { titulo: 'Pagamento devolvido', texto: 'O dinheiro voltou para a loja, e a licença continua valendo. Desfaça o pagamento da fatura ou, se a licença já começou, mude o fim dela na página da loja.' },
  contestada: { titulo: 'Pagamento contestado no cartão', texto: 'Quem pagou reclamou no banco. A licença continua valendo enquanto isso. Responda à contestação no prazo.' },
}

/** A situação em poucas palavras, com o prazo de quem ainda não pagou. */
export function situacaoDaFatura(f: Fatura) {
  if (f.situacao === 'paga') return `Paga em ${formatarData(f.pagoEm!)} (${formasDePagamento[f.forma!]})`
  if (f.situacao === 'cancelada') return 'Cancelada'
  if (f.situacao === 'atrasada') return `Atrasada ${haDias(-f.diasParaVencer)}`
  return f.diasParaVencer ? `Vence em ${contar(f.diasParaVencer, 'dia', 'dias')}` : 'Vence hoje'
}
