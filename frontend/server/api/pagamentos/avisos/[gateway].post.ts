/**
 * Leva à API os avisos das empresas de pagamento, sem sessão: quem confere a origem é a API.
 * O corpo vai como chegou, porque há empresas que o assinam. Com a API fora do ar, elas tentam de novo.
 */
const NAO_REPASSAR = ['cookie', 'host', 'connection', 'keep-alive', 'content-length', 'transfer-encoding', 'accept-encoding', 'expect', 'upgrade', 'x-chave-do-site']

const LIMITE = 64 * 1024

export default defineEventHandler(async (event) => {
  const partes: Uint8Array<ArrayBuffer>[] = []
  let tamanho = 0
  // O tamanho pode não vir no cabeçalho.
  for await (const parte of event.node.req as AsyncIterable<Uint8Array<ArrayBuffer>>) {
    tamanho += parte.length
    if (tamanho > LIMITE) throw createError({ statusCode: 413 })
    partes.push(parte)
  }
  const headers = Object.fromEntries(Object.entries(getHeaders(event)).filter((x): x is [string, string] => typeof x[1] === 'string' && !NAO_REPASSAR.includes(x[0])))
  const resposta = await fetch(`${useRuntimeConfig(event).apiBase}/pagamentos/avisos/${encodeURIComponent(getRouterParam(event, 'gateway') ?? '')}`, {
    method: 'POST', headers, body: new Blob(partes), signal: AbortSignal.timeout(8000),
  }).catch((e) => {
    throw createError({ statusCode: 502, cause: e })
  })
  setResponseStatus(event, resposta.status)
  setResponseHeader(event, 'Content-Type', 'application/json')
  return resposta.text()
})
