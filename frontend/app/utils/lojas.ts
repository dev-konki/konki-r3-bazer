export function situacaoLoja(l: LojaGerida) {
  if (!l.ativa) return 'Desativada, fora da vitrine'
  if (!l.licenciada) return 'Fora da vitrine, sem licença vigente'
  return l.exibir ? 'Na vitrine' : 'Escondida pela própria loja'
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

/** O que quem trabalha na loja precisa saber, ou vazio se está tudo certo. */
export function alertaDaLoja(l: UsoDaLoja) {
  if (!l.ativa) return 'A plataforma desativou esta loja. Ela não aparece para os clientes, mas nada foi apagado.'
  if (l.atual?.situacao === 'tolerancia') return 'A licença venceu. Fale com a plataforma e renove antes que a loja saia da vitrine.'
  if (l.naVitrine) return ''
  if (l.atual?.situacao === 'vigente') return 'A loja está escondida dos clientes. Quem edita a loja pode mostrá-la em Publicação.'
  if (l.proxima) return `A loja entra na vitrine em ${formatarData(l.proxima.inicio)}, quando a licença começar.`
  return l.atual
    ? 'A licença venceu e a loja saiu da vitrine. Nada foi apagado, e tudo volta com a renovação.'
    : 'A loja ainda não tem licença e não aparece para os clientes. Fale com a plataforma.'
}
