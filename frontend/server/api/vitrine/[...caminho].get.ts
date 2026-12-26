/** O que os clientes veem, sem entrar. Não leva nenhum dado da sessão. */
export default defineEventHandler(async (event) => {
  const resposta = await fetch(useRuntimeConfig(event).apiBase + event.path.slice('/api'.length)).catch(() => undefined)
  if (!resposta) throw createError({ statusCode: 502, message: 'O sistema está fora do ar.' })
  setResponseStatus(event, resposta.status)
  setResponseHeader(event, 'Cache-Control', 'no-store')
  setResponseHeader(event, 'Content-Type', 'application/json')
  return resposta.text()
})
