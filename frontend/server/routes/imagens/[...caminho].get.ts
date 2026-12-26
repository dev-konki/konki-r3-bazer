/** Imagens públicas, vindas da API. O armazém não fica exposto. */
export default defineEventHandler(async (event) => {
  const resposta = await fetch(useRuntimeConfig(event).apiBase + event.path).catch(() => undefined)
  if (!resposta?.ok) throw createError({ statusCode: resposta?.status === 404 ? 404 : 502 })
  setResponseHeaders(event, {
    'Content-Type': 'image/jpeg',
    'X-Content-Type-Options': 'nosniff',
    'Cache-Control': resposta.headers.get('Cache-Control') ?? 'no-store',
  })
  return sendStream(event, resposta.body!)
})
