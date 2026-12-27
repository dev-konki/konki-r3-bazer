/** Repassa o ZIP enquanto ele é montado. As outras chamadas leem a resposta inteira, e este arquivo pode ter gigabytes. */
export default defineEventHandler(async (event) => {
  const token = await tokenDeAcesso(event)
  if (!token) throw createError({ statusCode: 401, data: { erro: 'Entre para continuar.' } })
  const saida = event.node.res
  // Se a pessoa desiste, a API para de montar.
  const desistiu = new AbortController()
  saida.once('close', () => desistiu.abort())
  const resposta = await fetch(`${useRuntimeConfig(event).apiBase}/admin/empresas/${encodeURIComponent(getRouterParam(event, 'id')!)}/copia`, {
    headers: { Authorization: `Bearer ${token}` }, signal: desistiu.signal,
  }).catch((e) => {
    throw createError({ statusCode: 502, data: { erro: 'O sistema está fora do ar. Tente de novo em instantes.' }, cause: e })
  })
  if (!resposta.ok) throw createError({ statusCode: resposta.status, data: await resposta.json().catch(() => undefined) })
  setResponseHeaders(event, {
    'Content-Type': 'application/zip',
    'Content-Disposition': resposta.headers.get('Content-Disposition') ?? 'attachment',
    'Cache-Control': 'no-store',
  })
  event._handled = true
  // Se a API corta no meio, a conexão com o navegador também cai, e ele mostra que o arquivo não chegou inteiro.
  try {
    const leitor = resposta.body!.getReader()
    for (let parte = await leitor.read(); !parte.done; parte = await leitor.read()) {
      // Espera quem baixa devagar, para o arquivo não se acumular na memória.
      if (!saida.write(parte.value) && !saida.destroyed) {
        await new Promise<void>((seguir) => {
          const pronto = () => {
            saida.off('drain', pronto)
            saida.off('close', pronto)
            seguir()
          }
          saida.on('drain', pronto)
          saida.on('close', pronto)
        })
      }
    }
    saida.end()
  }
  catch (e) {
    console.error('cópia da empresa interrompida:', e instanceof Error ? e.message : e)
    saida.destroy()
  }
})
