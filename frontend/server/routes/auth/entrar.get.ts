import * as oidc from 'openid-client'

/** Leva à tela de login do Zitadel. */
export default defineEventHandler(async (event) => {
  const { siteUrl, oidc: { projectId } } = useRuntimeConfig(event)
  const config = await configOidc(event)
  const verificador = oidc.randomPKCECodeVerifier()
  const estado = oidc.randomState()
  const nonce = oidc.randomNonce()
  await (await loginEmAndamento(event)).update({ verificador, estado, nonce, para: caminhoInterno(getQuery(event).para) })

  return sendRedirect(event, oidc.buildAuthorizationUrl(config, {
    redirect_uri: `${siteUrl}/auth/retorno`,
    scope: `openid offline_access urn:zitadel:iam:org:project:id:${projectId}:aud`,
    code_challenge: await oidc.calculatePKCECodeChallenge(verificador),
    code_challenge_method: 'S256',
    state: estado,
    nonce,
  }).href)
})
