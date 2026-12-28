/** Leva a denúncia de qualquer pessoa à API, sem dizer quem é, mesmo que ela tenha entrado com uma conta. */
export default defineEventHandler(async (event) => {
  const origem = getHeader(event, 'sec-fetch-site')
  if (origem && origem !== 'same-origin') throw createError({ statusCode: 403 })
  if (!(Number(getHeader(event, 'content-length')) <= 10_000)) throw createError({ statusCode: 413, data: { erro: 'O texto é longo demais.' } })
  const corpo = await readBody<Record<string, unknown>>(event) ?? {}
  const texto = (campo: string) => typeof corpo[campo] === 'string' ? corpo[campo] : ''
  const resposta = await fetch(`${useRuntimeConfig(event).apiBase}/vitrine/denuncias`, {
    method: 'POST', headers: { 'Content-Type': 'application/json' },
    body: JSON.stringify(Object.fromEntries(['loja', 'produto', 'motivo', 'texto', 'email'].map(c => [c, texto(c)]))),
  }).catch((e) => {
    throw createError({ statusCode: 502, data: { erro: 'O sistema está fora do ar. Tente de novo em instantes.' }, cause: e })
  })
  setResponseStatus(event, resposta.status)
  if (resposta.status === 204) return null
  setResponseHeader(event, 'Content-Type', 'application/json')
  return resposta.text()
})
