import * as oidc from 'openid-client'

/** Leva à tela de login do Zitadel, na organização dos lojistas ou na dos clientes. */
export default defineEventHandler(async (event) => {
  const { siteUrl, prototipo, oidc: { projectId, orgLojistas, orgClientes } } = useRuntimeConfig(event)
  const config = await configOidc(event)
  const { como: pedido, para } = getQuery(event)
  const como: TipoConta = pedido === 'cliente' ? 'cliente' : 'lojista'
  if (como === 'cliente' && !prototipo) throw createError({ statusCode: 404, message: 'Página não encontrada' })
  const verificador = oidc.randomPKCECodeVerifier()
  const estado = oidc.randomState()
  const nonce = oidc.randomNonce()
  await (await loginEmAndamento(event)).update({ verificador, estado, nonce, como, para: caminhoInterno(para, como === 'cliente' ? '/conta' : '/painel') })

  return sendRedirect(event, oidc.buildAuthorizationUrl(config, {
    redirect_uri: `${siteUrl}/auth/retorno`,
    // O cliente não usa a API: não recebe token de renovação nem acesso a ela.
    scope: como === 'cliente'
      ? `openid profile email urn:zitadel:iam:org:id:${orgClientes}`
      : `openid offline_access urn:zitadel:iam:org:id:${orgLojistas} urn:zitadel:iam:org:project:id:${projectId}:aud`,
    code_challenge: await oidc.calculatePKCECodeChallenge(verificador),
    code_challenge_method: 'S256',
    state: estado,
    nonce,
  }).href)
})
