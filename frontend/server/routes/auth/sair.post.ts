import * as oidc from 'openid-client'

/** Encerra a sessão aqui e no Zitadel. */
export default defineEventHandler(async (event) => {
  const sessao = await sessaoDe(event)
  const { identidade } = sessao.data
  await sessao.clear()
  if (!identidade) return sendRedirect(event, '/entrar', 303)
  const url = oidc.buildEndSessionUrl(await configOidc(event), {
    id_token_hint: identidade, post_logout_redirect_uri: `${useRuntimeConfig(event).siteUrl}/entrar`,
  })
  return sendRedirect(event, url.href, 303)
})
