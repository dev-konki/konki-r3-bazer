/** Repassa o pedido à API com o token da sessão. Cookies e outros cabeçalhos ficam aqui. */
export default defineEventHandler(async (event) => {
  const token = await tokenDeAcesso(event)
  if (!token) throw createError({ statusCode: 401, data: { erro: 'Entre para continuar.' } })

  const corpo = ['GET', 'HEAD'].includes(event.method) ? undefined : await readRawBody(event)
  const resposta = await fetch(useRuntimeConfig(event).apiBase + event.path.slice('/api'.length), {
    method: event.method,
    headers: { 'Authorization': `Bearer ${token}`, 'Content-Type': 'application/json' },
    body: corpo || undefined,
  }).catch((e) => {
    throw createError({ statusCode: 502, data: { erro: 'O sistema está fora do ar. Tente de novo em instantes.' }, cause: e })
  })
  setResponseStatus(event, resposta.status)
  setResponseHeader(event, 'Cache-Control', 'no-store')
  if (resposta.status === 204) return null
  setResponseHeader(event, 'Content-Type', 'application/json')
  return resposta.text()
})
