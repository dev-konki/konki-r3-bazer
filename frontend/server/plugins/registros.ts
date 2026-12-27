import type { H3Event } from 'h3'

/**
 * Anota de onde o site é usado, como exige o Marco Civil da Internet, e manda à API em lotes.
 * Só data, hora, IP e porta: nem a página, nem quem era. Cada conexão é anotada uma vez por minuto.
 */
const INTERVALO = 10_000
const LOTE = 500
/** Com a API fora do ar, os registros esperam aqui, até este limite. */
const MAXIMO = 100_000

interface Acesso { quando: string, ip: string, porta: number }

function origem(event: H3Event, atrasDeProxy: boolean) {
  // Só com um proxy nosso na frente, que troca estes cabeçalhos. Sem ele, qualquer visitante escolheria o próprio IP.
  if (atrasDeProxy) return { ip: getHeader(event, 'x-real-ip') ?? '', porta: Number(getHeader(event, 'x-real-port')) || 0 }
  const { remoteAddress, remotePort } = event.node.req.socket
  return { ip: remoteAddress ?? '', porta: remotePort ?? 0 }
}

export default defineNitroPlugin((nitro) => {
  const { apiBase, registrosChave, atrasDeProxy } = useRuntimeConfig()
  if (!registrosChave) return console.error('NUXT_REGISTROS_CHAVE não definida: os acessos não estão sendo registrados.')
  let espera: Acesso[] = []
  let vistos = new Set<string>()
  let minuto = ''
  let enviando: Promise<void> | undefined

  nitro.hooks.hook('request', (event) => {
    // Arquivos do site e fotos acompanham uma página, que já foi anotada.
    if (/^\/(_|imagens\/|api\/health)/.test(event.path)) return
    const { ip, porta } = origem(event, atrasDeProxy)
    if (!ip) return // chamada do próprio servidor, ao montar uma página
    const quando = new Date().toISOString()
    if (quando.slice(0, 16) !== minuto) {
      minuto = quando.slice(0, 16)
      vistos = new Set()
    }
    const chave = `${ip} ${porta}`
    if (vistos.has(chave) || espera.length >= MAXIMO) return
    vistos.add(chave)
    espera.push({ quando, ip, porta })
    if (espera.length === MAXIMO) console.error('registros de acesso: limite de espera atingido, os próximos serão perdidos')
  })

  async function enviar() {
    while (espera.length) {
      const lote = espera.slice(0, LOTE)
      const resposta = await fetch(`${apiBase}/registros`, {
        method: 'POST',
        headers: { 'Content-Type': 'application/json', 'X-Chave-Do-Site': registrosChave },
        body: JSON.stringify(lote),
        signal: AbortSignal.timeout(5000),
      })
      if (!resposta.ok) throw new Error(`a API respondeu ${resposta.status}`)
      espera = espera.slice(lote.length)
    }
  }
  /** Uma vez de cada vez. O que falhar fica para a próxima. */
  function tentar() {
    enviando ??= enviar()
      .catch(e => console.error('registros de acesso não enviados:', e instanceof Error ? e.message : e))
      .finally(() => { enviando = undefined })
    return enviando
  }
  const relogio = setInterval(tentar, INTERVALO)
  nitro.hooks.hook('close', async () => {
    clearInterval(relogio)
    await enviando
    await tentar()
  })
})
