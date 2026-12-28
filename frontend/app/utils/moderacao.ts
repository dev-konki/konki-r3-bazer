/** Os mesmos de backend/internal/moderacao. Os três últimos antes de "outro" são urgentes. */
export const motivosModeracao: Record<MotivoModeracao, string> = {
  falsificado: 'Produto falsificado',
  imagem: 'Foto ou marca usada sem autorização',
  enganoso: 'Anúncio enganoso',
  proibido: 'Produto proibido ou perigoso',
  ofensivo: 'Conteúdo ofensivo ou discriminatório',
  exposicao: 'Exposição de uma pessoa, nudez ou criança',
  outro: 'Outro motivo',
}

export const decisoesModeracao: Record<DecisaoModeracao, string> = {
  sem_problema: 'Sem problema',
  corrigido: 'Corrigido pela loja',
  retirado: 'Produto fora da vitrine',
  loja_desativada: 'Loja fora do ar',
}

/** Quem está com o caso e em que pé ele está. */
export function situacaoDoCaso(c: CasoNaLista) {
  if (c.situacao === 'encerrado') return `${decisoesModeracao[c.decisao!]}, em ${formatarData(c.encerradoEm!)}`
  const com = c.responsavel ? `com ${c.responsavel}` : 'sem responsável'
  return c.situacao === 'loja' ? `Esperando a loja, ${com}` : c.responsavel ? `Em análise, ${com}` : 'Na fila'
}

export function prazoDoCaso(c: CasoNaLista) {
  return c.atrasado ? `Atrasado, venceu em ${formatarData(c.prazo)}` : `Até ${formatarData(c.prazo)}`
}

export const feitosNosCasos: Record<EventoDoCaso['tipo'], string> = {
  abrir: 'abriu o caso ao conferir o produto',
  assumir: 'assumiu o caso',
  devolver: 'devolveu o caso à fila',
  passar: 'passou o caso',
  encaminhar: 'encaminhou à administração',
  anotar: 'anotou',
  pedir_correcao: 'pediu uma correção à loja',
  sem_problema: 'encerrou sem encontrar problema',
  corrigido: 'encerrou como corrigido',
  retirar: 'tirou o produto da vitrine',
  desativar_loja: 'tirou a loja do ar',
  reabrir: 'reabriu o caso',
  responder: 'respondeu pela loja',
  contestar: 'contestou pela loja',
  saiu: 'saiu da moderação, e o caso ficou sem responsável',
}
export function descreverEvento(e: EventoDoCaso) {
  return `${e.quem ?? 'Conta excluída'} ${feitosNosCasos[e.tipo]}${e.tipo === 'passar' ? ` para ${e.para ?? 'uma conta excluída'}` : ''}`
}

/** As mesmas falas, vistas pela loja. */
export const falasDaLoja: Partial<Record<EventoDoCaso['tipo'], string>> = {
  pedir_correcao: 'A moderação pediu uma correção',
  sem_problema: 'A moderação encerrou sem encontrar problema',
  corrigido: 'A moderação aceitou a correção',
  retirar: 'A moderação tirou o produto da vitrine',
  desativar_loja: 'A moderação tirou a loja do ar',
  responder: 'Resposta da loja',
  contestar: 'Contestação da loja',
}

const relogio = new Intl.DateTimeFormat('pt-BR', { dateStyle: 'short', timeStyle: 'short', timeZone: 'America/Sao_Paulo' })
/** "28/12/2026, 14:30", no fuso da plataforma. */
export function formatarMomento(iso: string) {
  return relogio.format(new Date(iso))
}
