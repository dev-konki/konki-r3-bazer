export function situacaoLoja(l: LojaGerida) {
  if (!l.ativa) return 'Desativada, fora da vitrine'
  return l.naVitrine ? 'Na vitrine' : 'Fora da vitrine, sem licença vigente'
}

/** O que dizer do convite depois de cadastrar, trocar o dono ou reenviar. */
export function textoConvite({ dono, conviteEnviado }: DonoConvidado) {
  if (!dono.convitePendente) return `${dono.nome} já tem conta e vê a loja ao entrar.`
  return conviteEnviado ? `Convite enviado para ${dono.email}.` : 'O convite não saiu. Reenvie na página da loja.'
}
