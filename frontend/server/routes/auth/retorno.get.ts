import * as oidc from 'openid-client'

/** Recebe a pessoa de volta do Zitadel e abre a sessão. */
export default defineEventHandler(async (event) => {
  const login = await loginEmAndamento(event)
  const { verificador, estado, nonce, para } = login.data
  await login.clear()
  if (!verificador) return sendRedirect(event, '/entrar?erro=1')
  try {
    const url = new URL(event.path, useRuntimeConfig(event).siteUrl)
    const tokens = await oidc.authorizationCodeGrant(await configOidc(event), url, {
      pkceCodeVerifier: verificador, expectedState: estado, expectedNonce: nonce, idTokenExpected: true,
    })
    await (await sessaoDe(event)).update(guardar(tokens))
  }
  catch (e) {
    console.error('retorno do login recusado:', e instanceof Error ? e.message : e)
    return sendRedirect(event, '/entrar?erro=1')
  }
  return sendRedirect(event, caminhoInterno(para))
})
