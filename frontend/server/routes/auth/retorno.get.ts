import * as oidc from 'openid-client'

/** Recebe a pessoa de volta do Zitadel e abre a sessão. */
export default defineEventHandler(async (event) => {
  const login = await concluirLogin(event, getQuery(event).state)
  if (!login) {
    // O navegador pode abrir este endereço de novo depois de já ter dado certo. O código é ignorado, e vale a sessão aberta.
    const aberta = await tokenDeAcesso(event).then(Boolean, () => false)
    console.warn('retorno sem login em andamento; sessão aberta:', aberta)
    if (!aberta) return sendRedirect(event, '/entrar?erro=1')
    return sendRedirect(event, (await sessaoDe(event)).data.cliente ? '/conta' : '/painel')
  }
  const { verificador, estado, nonce, para, como } = login
  try {
    const url = new URL(event.path, useRuntimeConfig(event).siteUrl)
    const config = await configOidc(event)
    const tokens = await oidc.authorizationCodeGrant(config, url, {
      pkceCodeVerifier: verificador, expectedState: estado, expectedNonce: nonce, idTokenExpected: true,
    })
    await encerrarSessao(event) // nada da conta anterior continua valendo
    await (await saidaDe(event)).update({ identidade: tokens.id_token })
    const sessao = await sessaoDe(event)
    if (como === 'cliente') {
      const entrada = await fetch(`${useRuntimeConfig(event).apiBase}/cliente/entrada`, { method: 'POST', headers: { Authorization: `Bearer ${tokens.access_token}` } })
      if (!entrada.ok) {
        const { erro } = await entrada.json().catch(() => ({})) as { erro?: string }
        console.error('entrada do cliente recusada:', entrada.status, erro)
        return sendRedirect(event, `/entrar?erro=${entrada.status !== 403 ? 1 : erro?.includes('bloqueada') ? 'bloqueada' : 'outra'}`)
      }
      const { nome, email } = await entrada.json() as { nome: string, email: string }
      await sessao.update({ ...guardar(tokens), cliente: { nome, email } })
    }
    else await sessao.update(guardar(tokens))
  }
  catch (e) {
    console.error('retorno do login recusado:', e instanceof Error ? e.message : e)
    return sendRedirect(event, '/entrar?erro=1')
  }
  return sendRedirect(event, caminhoInterno(para, '/painel'))
})
