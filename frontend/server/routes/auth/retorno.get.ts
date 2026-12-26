import * as oidc from 'openid-client'

/** Recebe a pessoa de volta do Zitadel e abre a sessão. */
export default defineEventHandler(async (event) => {
  const login = await loginEmAndamento(event)
  const { verificador, estado, nonce, para, como } = login.data
  await login.clear()
  if (!verificador) return sendRedirect(event, '/entrar?erro=1')
  try {
    const url = new URL(event.path, useRuntimeConfig(event).siteUrl)
    const config = await configOidc(event)
    const tokens = await oidc.authorizationCodeGrant(config, url, {
      pkceCodeVerifier: verificador, expectedState: estado, expectedNonce: nonce, idTokenExpected: true,
    })
    // O Zitadel não põe nome e e-mail no token de identidade.
    const perfil = como === 'cliente' ? await oidc.fetchUserInfo(config, tokens.access_token, tokens.claims()!.sub) : undefined
    const sessao = await sessaoDe(event)
    await sessao.clear() // nada da conta anterior continua valendo
    if (perfil) {
      const email = perfil.email ?? ''
      await sessao.update({ identidade: tokens.id_token, cliente: { nome: perfil.name ?? email, email } })
    }
    else await sessao.update(guardar(tokens))
  }
  catch (e) {
    console.error('retorno do login recusado:', e instanceof Error ? e.message : e)
    return sendRedirect(event, '/entrar?erro=1')
  }
  return sendRedirect(event, caminhoInterno(para, '/painel'))
})
