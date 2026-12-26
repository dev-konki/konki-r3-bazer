import type { H3Event } from 'h3'
import * as oidc from 'openid-client'

let config: Promise<oidc.Configuration> | undefined

/** De dentro de um container, o endereço público (localhost) não chega ao Zitadel. Os cabeçalhos dizem a ele qual é. */
function pelaRedeInterna(issuer: string, interna: string): oidc.CustomFetch {
  const publica = new URL(issuer)
  return (url, opcoes) => {
    const { pathname, search } = new URL(url)
    return fetch(new URL(pathname + search, interna), {
      ...opcoes,
      body: opcoes.body as BodyInit | null | undefined,
      headers: { ...opcoes.headers, 'x-zitadel-instance-host': publica.hostname, 'x-zitadel-public-host': publica.host },
    })
  }
}

/** Endereços e chaves do Zitadel, lidos uma vez. Uma falha não fica guardada. */
export function configOidc(event: H3Event) {
  const { issuer, clientId, urlInterna } = useRuntimeConfig(event).oidc
  config ??= oidc.discovery(new URL(issuer), clientId, undefined, oidc.None(), {
    // Sem HTTPS só no desenvolvimento, conforme o endereço configurado.
    execute: issuer.startsWith('http://') ? [oidc.allowInsecureRequests] : [],
    ...(urlInterna ? { [oidc.customFetch]: pelaRedeInterna(issuer, urlInterna) } : {}),
  }).catch((e) => {
    config = undefined
    throw e
  })
  return config
}

function opcoesCookie(event: H3Event) {
  return { httpOnly: true, sameSite: 'lax', secure: useRuntimeConfig(event).siteUrl.startsWith('https://'), path: '/' } as const
}

interface Sessao { acesso: string, renovacao: string, expira: number, cliente: { nome: string, email: string } }

/** Sessão no cookie, cifrada. Os tokens nunca chegam ao JavaScript do navegador. */
export function sessaoDe(event: H3Event) {
  return useSession<Partial<Sessao>>(event, {
    name: 'konki_sessao', password: useRuntimeConfig(event).sessaoSenha, maxAge: 60 * 60 * 24 * 30, cookie: opcoesCookie(event), sessionHeader: false,
  })
}

/** Token usado só para sair do Zitadel. Fica em outro cookie porque os navegadores descartam os que passam de 4 KB. */
export function saidaDe(event: H3Event) {
  return useSession<{ identidade?: string }>(event, {
    name: 'konki_saida', password: useRuntimeConfig(event).sessaoSenha, maxAge: 60 * 60 * 24 * 30, cookie: opcoesCookie(event), sessionHeader: false,
  })
}

export async function encerrarSessao(event: H3Event) {
  await (await sessaoDe(event)).clear()
  await (await saidaDe(event)).clear()
}

interface Login { verificador: string, estado: string, nonce: string, para: string, como: TipoConta }

/** Guarda o que o retorno do login precisa conferir. São vários porque a pessoa pode começar em mais de uma aba. */
function loginsEmAndamento(event: H3Event) {
  return useSession<{ logins?: Login[] }>(event, {
    name: 'konki_login', password: useRuntimeConfig(event).sessaoSenha, maxAge: 60 * 15, cookie: opcoesCookie(event), sessionHeader: false,
  })
}

/** Só os 3 mais recentes, para o cookie não passar de 4 KB. */
export async function iniciarLogin(event: H3Event, login: Login) {
  const guardados = await loginsEmAndamento(event)
  await guardados.update({ logins: [login, ...guardados.data.logins ?? []].slice(0, 3) })
}

/** Cada login vale uma vez. Os das outras abas continuam. */
export async function concluirLogin(event: H3Event, estado: unknown) {
  const guardados = await loginsEmAndamento(event)
  const logins = guardados.data.logins ?? []
  const login = logins.find(l => l.estado === estado)
  if (login) await guardados.update({ logins: logins.filter(l => l !== login) })
  return login
}

export function guardar(t: oidc.TokenEndpointResponse & oidc.TokenEndpointResponseHelpers, anterior: Partial<Sessao> = {}): Partial<Sessao> {
  return {
    acesso: t.access_token,
    renovacao: t.refresh_token ?? anterior.renovacao,
    expira: Date.now() + (t.expiresIn() ?? 0) * 1000,
  }
}

/**
 * O Zitadel troca o token de renovação a cada uso. Pedidos simultâneos com o mesmo token
 * esperam a mesma resposta, que vale mais alguns segundos para quem ainda tem o cookie antigo.
 */
const renovacoes = new Map<string, Promise<Partial<Sessao>>>()

function renovar(event: H3Event, atual: Partial<Sessao>) {
  const chave = atual.renovacao!
  let pedido = renovacoes.get(chave)
  if (!pedido) {
    pedido = configOidc(event).then(c => oidc.refreshTokenGrant(c, chave)).then(t => guardar(t, atual))
    renovacoes.set(chave, pedido)
    const esquecer = () => setTimeout(() => renovacoes.delete(chave), 30_000)
    pedido.then(esquecer, () => renovacoes.delete(chave))
  }
  return pedido
}

/** Token para chamar a API, renovado se estiver no fim. Indefinido se a pessoa precisa entrar. */
export async function tokenDeAcesso(event: H3Event) {
  const sessao = await sessaoDe(event)
  if (!sessao.data.acesso) return undefined
  if (sessao.data.expira! - Date.now() > 60_000) return sessao.data.acesso
  if (!sessao.data.renovacao) return undefined
  try {
    const nova = await renovar(event, sessao.data)
    await sessao.update(nova)
    return nova.acesso
  }
  catch (e) {
    // Recusa do Zitadel encerra a sessão. Zitadel fora do ar não.
    if (!(e instanceof oidc.ResponseBodyError)) throw createError({ statusCode: 503, message: 'O login está fora do ar. Tente de novo em instantes.', cause: e })
    await encerrarSessao(event)
    return undefined
  }
}

/** Só caminhos do próprio site, para o login não virar atalho para outro endereço. */
export function caminhoInterno(valor: unknown, padrao: string) {
  if (typeof valor !== 'string' || !valor.startsWith('/')) return padrao
  const base = 'http://interno.invalid'
  const url = URL.canParse(valor, base) ? new URL(valor, base) : undefined
  return url?.origin === base && !url.pathname.startsWith('//') ? url.pathname + url.search : padrao
}
