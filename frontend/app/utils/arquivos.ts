export const formatosImagem = 'image/jpeg,image/png,image/webp'
export const tamanhoMaximoMb = 10

/** Endereço de uma imagem guardada, a partir da chave que a API devolve. */
export function urlImagem(chave: string, lado: 400 | 900 | 1600) {
  return `/imagens/${chave}/${lado}.jpg`
}

/** Motivo da recusa, ou vazio se a imagem serve. */
export function recusarImagem(a: File) {
  if (!formatosImagem.split(',').includes(a.type)) return `${a.name}: use JPG, PNG ou WebP.`
  if (a.size > tamanhoMaximoMb * 1024 * 1024) return `${a.name}: passa de ${tamanhoMaximoMb} MB.`
  return ''
}

export function baixar(nome: string, conteudo: string) {
  const url = URL.createObjectURL(new Blob(['\uFEFF', conteudo], { type: 'text/csv;charset=utf-8' }))
  Object.assign(document.createElement('a'), { href: url, download: nome }).click()
  setTimeout(() => URL.revokeObjectURL(url), 1000)
}

/** Células que começam com =, +, - ou @ viram fórmula no Excel; o apóstrofo evita isso. */
export function escreverCsv(linhas: string[][]) {
  return linhas.map(l => l.map((c) => {
    const seguro = /^[=+\-@]/.test(c) ? `'${c}` : c
    return /[;"\n\r]/.test(seguro) ? `"${seguro.replace(/"/g, '""')}"` : seguro
  }).join(';')).join('\r\n')
}

/** Aceita ponto e vírgula ou vírgula como separador, e campos entre aspas. */
export function lerCsv(texto: string) {
  const limpo = texto.replace(/^\uFEFF/, '')
  const separador = limpo.split('\n')[0]!.includes(';') ? ';' : ','
  const linhas: string[][] = [[]]
  let celula = ''
  let aspas = false
  for (let i = 0; i < limpo.length; i++) {
    const c = limpo[i]!
    if (aspas) {
      if (c === '"' && limpo[i + 1] === '"') { celula += '"'; i++ }
      else if (c === '"') aspas = false
      else celula += c
    }
    else if (c === '"') aspas = true
    else if (c === separador) { linhas.at(-1)!.push(celula); celula = '' }
    else if (c === '\n') { linhas.at(-1)!.push(celula); celula = ''; linhas.push([]) }
    else if (c !== '\r') celula += c
  }
  linhas.at(-1)!.push(celula)
  return linhas.map(l => l.map(c => c.trim())).filter(l => l.some(Boolean))
}
