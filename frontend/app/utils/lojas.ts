export function situacaoLoja(l: LojaGerida) {
  if (!l.ativa) return 'Desativada, fora da vitrine'
  return l.naVitrine ? 'Na vitrine' : 'Fora da vitrine, sem licença vigente'
}

/** O que dizer do convite depois de cadastrar, trocar o dono ou reenviar. */
export function textoConvite({ dono, conviteEnviado }: DonoConvidado) {
  if (!dono.convitePendente) return `${dono.nome} já tem conta e vê a loja ao entrar.`
  return conviteEnviado ? `Convite enviado para ${dono.email}.` : 'O convite não saiu. Reenvie na página da loja.'
}

export const nomesPeriodos = { 1: 'mês', 3: 'trimestre', 12: 'ano' }

export function precoPorPeriodo(p: Pick<PlanoGerido, 'precoCentavos' | 'periodoMeses'>) {
  return p.precoCentavos ? `${formatarPreco(p.precoCentavos)} por ${nomesPeriodos[p.periodoMeses]}` : 'Gratuito'
}

/** O dia seguinte a uma data como 2026-12-31. */
export function diaSeguinte(iso: string) {
  const d = new Date(`${iso}T00:00:00Z`)
  d.setUTCDate(d.getUTCDate() + 1)
  return d.toISOString().slice(0, 10)
}
