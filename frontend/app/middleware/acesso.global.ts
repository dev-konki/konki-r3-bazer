/** Os painéis só abrem para quem entrou e tem acesso. A API confere de novo em cada pedido. */
export default defineNuxtRouteMiddleware(async (to) => {
  const area = /^\/(admin|moderacao|painel)(\/|$)/.exec(to.path)?.[1]
  if (!area) return

  // O servidor já recusou e mostrou a página de erro.
  const nuxt = useNuxtApp()
  if (import.meta.client && nuxt.isHydrating && nuxt.payload.error) return

  const eu = useEu()
  if (!eu.value) {
    try {
      eu.value = await useRequestFetch()<Eu>('/api/eu')
    }
    catch (e) {
      const { statusCode } = e as { statusCode?: number }
      if (statusCode === 401) return irParaLogin(to.fullPath)
      return abortNavigation(createError(statusCode === 403
        ? { statusCode: 403, message: 'Sua conta não tem acesso ao sistema. Fale com quem convidou você.', fatal: true }
        : { statusCode: 503, message: 'O sistema está fora do ar.', fatal: true }))
    }
  }
  const { adminPlataforma, moderador, lojas } = eu.value
  const recusar = (message: string) => abortNavigation(createError({ statusCode: 403, message, fatal: true }))
  if (area === 'moderacao') {
    // Os termos são de quem tem loja. Quem só modera não os aceita.
    if (!adminPlataforma && !moderador) return recusar('Só quem modera a plataforma abre esta página.')
    if (!adminPlataforma && /^\/moderacao\/(encaminhados|equipe)/.test(to.path)) return recusar('Só quem administra a plataforma abre esta página.')
    return
  }
  if (area === 'admin') return adminPlataforma ? undefined : recusar('Só quem administra a plataforma abre esta página.')
  if (to.path === '/painel' && !lojas.length && (adminPlataforma || moderador)) return navigateTo(adminPlataforma ? '/admin' : '/moderacao')
  if (!eu.value.aceitouTermos) return navigateTo(enderecoAceite('lojista', to.fullPath))
  const { loja } = to.params as { loja?: string }
  if (loja && !useAcesso().acessoA(loja)) return abortNavigation(createError({ statusCode: 404, message: 'Loja não encontrada', fatal: true }))
})
