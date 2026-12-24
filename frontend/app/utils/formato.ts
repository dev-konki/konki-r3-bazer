const moeda = new Intl.NumberFormat('pt-BR', { style: 'currency', currency: 'BRL' })

export function formatarPreco(centavos: number) {
  return moeda.format(centavos / 100)
}

export function contar(n: number, singular: string, plural: string) {
  return `${n} ${n === 1 ? singular : plural}`
}

export type SituacaoLicenca = 'vigente' | 'tolerancia' | 'vencida'

export function situacaoLicenca(l: Licenca): SituacaoLicenca {
  if (l.diasRestantes >= 0) return 'vigente'
  return -l.diasRestantes <= l.diasTolerancia ? 'tolerancia' : 'vencida'
}

export const nomesPermissoes: Record<Permissao, string> = {
  'produtos.editar': 'Editar produtos',
  'produtos.publicar': 'Publicar produtos',
  'loja.editar': 'Editar dados da loja',
  'equipe.gerenciar': 'Gerenciar equipe',
}
