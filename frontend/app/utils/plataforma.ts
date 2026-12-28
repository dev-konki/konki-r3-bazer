export function formatarCnpj(cnpj: string) {
  return cnpj.replace(/^(.{2})(.{3})(.{3})(.{4})(.{2})$/, '$1.$2.$3/$4-$5')
}

export function linkTelefone(telefone: string) {
  return `tel:${telefone.replace(/[^\d+]/g, '')}`
}

const escapar = (s: string) => s.replace(/&/g, '&amp;').replace(/</g, '&lt;').replace(/>/g, '&gt;').replace(/"/g, '&quot;')

/** Troca o que está entre colchetes nos textos legais. O que ainda não foi informado continua entre colchetes. */
export function preencherTexto(html: string, p: Plataforma | null | undefined, site: string) {
  if (!p) return html
  const email = (e: string) => e && `<a href="mailto:${escapar(e)}">${escapar(e)}</a>`
  const valores: Record<string, string> = {
    'ENDEREÇO DO SITE': escapar(site),
    'CIDADE/UF': p.cidade && escapar(`${p.cidade}/${p.uf}`),
    'DIAS DE TOLERÂNCIA': contar(p.diasTolerancia, 'dia', 'dias'),
    'RAZÃO SOCIAL': escapar(p.razaoSocial),
    'CNPJ': escapar(formatarCnpj(p.cnpj)),
    'ENDEREÇO COMPLETO': escapar(p.endereco),
    'TELEFONE': escapar(p.telefone),
    'E-MAIL DE ATENDIMENTO': email(p.emailAtendimento),
    'E-MAIL DE DENÚNCIAS': email(p.emailDenuncias),
    'E-MAIL DE PRIVACIDADE': email(p.emailPrivacidade),
  }
  return html.replace(/\[([^\]]+)\]/g, (tudo, nome: string) => valores[nome] || tudo)
}
