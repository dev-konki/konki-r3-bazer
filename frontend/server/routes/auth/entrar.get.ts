import * as oidc from 'openid-client'

/** Leva à tela de login do Zitadel, na organização dos lojistas ou na dos clientes. */
export default defineEventHandler(async (event) => {
  const { siteUrl, oidc: { projectId, orgLojistas, orgClientes } } = useRuntimeConfig(event)
  const config = await configOidc(event)
  const { como: pedido, para } = getQuery(event)
  const como: TipoConta = pedido === 'cliente' ? 'cliente' : 'lojista'
  const verificador = oidc.randomPKCECodeVerifier()
  const estado = oidc.randomState()
  const nonce = oidc.randomNonce()
  const padrao = como === 'cliente' ? '/conta' : '/painel'
  const destino = caminhoInterno(para, padrao)
  await iniciarLogin(event, { verificador, estado, nonce, como, para: destino.length > 600 ? padrao : destino })

  return sendRedirect(event, oidc.buildAuthorizationUrl(config, {
    redirect_uri: `${siteUrl}/auth/retorno`,
    // Do cliente, a API lê o nome, o e-mail e a organização no Zitadel, com o token dele.
    scope: [
      'openid offline_access', `urn:zitadel:iam:org:project:id:${projectId}:aud`,
      como === 'cliente' ? `profile email urn:zitadel:iam:user:resourceowner urn:zitadel:iam:org:id:${orgClientes}` : `urn:zitadel:iam:org:id:${orgLojistas}`,
    ].join(' '),
    code_challenge: await oidc.calculatePKCECodeChallenge(verificador),
    code_challenge_method: 'S256',
    state: estado,
    nonce,
  }).href)
})
