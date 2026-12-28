/**
 * Avisa a API que uma página foi aberta ou que um contato foi tocado, sem dizer por quem.
 * Quem entrou como lojista não conta, para a equipe não inflar os próprios números. Robôs que se identificam também não.
 */
export default defineEventHandler(async (event) => {
  setResponseStatus(event, 204)
  const origem = getHeader(event, 'sec-fetch-site')
  if (origem && origem !== 'same-origin') throw createError({ statusCode: 403 })
  if (/bot|crawl|spider|headless/i.test(getHeader(event, 'user-agent') ?? 'bot')) return null
  // Sem o cookie, ler a sessão criaria uma vazia para cada visitante.
  if (getCookie(event, 'konki_sessao')) {
    const { acesso, cliente } = (await sessaoDe(event)).data
    if (acesso && !cliente) return null
  }
  if (!(Number(getHeader(event, 'content-length')) <= 1000)) throw createError({ statusCode: 413 })
  const { tipo, produto } = await readBody<{ tipo?: unknown, produto?: unknown }>(event) ?? {}
  const loja = encodeURIComponent(getRouterParam(event, 'loja', { decode: true }) ?? '')
  const resposta = await fetch(`${useRuntimeConfig(event).apiBase}/vitrine/lojas/${loja}/acessos`, {
    method: 'POST', headers: { 'Content-Type': 'application/json' }, body: JSON.stringify({ tipo: String(tipo ?? ''), produto: String(produto ?? '') }),
  }).catch(() => undefined)
  if (!resposta?.ok) setResponseStatus(event, resposta?.status ?? 502)
  return null
})
