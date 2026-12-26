/** Exclui a conta do cliente e encerra a sessão, que não vale mais. Só o próprio site pode pedir: o cookie é SameSite. */
export default defineEventHandler(async (event) => {
  const token = await tokenDeAcesso(event)
  if (!token) throw createError({ statusCode: 401, data: { erro: 'Entre para continuar.' } })
  const resposta = await fetch(`${useRuntimeConfig(event).apiBase}/cliente`, { method: 'DELETE', headers: { Authorization: `Bearer ${token}` } }).catch((e) => {
    throw createError({ statusCode: 502, data: { erro: 'O sistema está fora do ar. Tente de novo em instantes.' }, cause: e })
  })
  if (!resposta.ok) throw createError({ statusCode: resposta.status, data: await resposta.json().catch(() => undefined) })
  await encerrarSessao(event)
  setResponseStatus(event, 204)
  return null
})
