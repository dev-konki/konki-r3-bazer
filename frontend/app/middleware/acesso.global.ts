/** Os painéis só abrem para quem entrou e tem acesso. A API confere de novo em cada pedido. */
export default defineNuxtRouteMiddleware(async (to) => {
  const admin = /^\/admin(\/|$)/.test(to.path)
  if (!admin && !/^\/painel(\/|$)/.test(to.path)) return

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
  if (!eu.value.aceitouTermos) return navigateTo(enderecoAceite('lojista', to.fullPath))
  if (admin) {
    if (eu.value.adminPlataforma) return
    return abortNavigation(createError({ statusCode: 403, message: 'Só quem administra a plataforma abre esta página.', fatal: true }))
  }
  if (to.path === '/painel' && !eu.value.lojas.length && eu.value.adminPlataforma) return navigateTo('/admin')
  const { loja } = to.params as { loja?: string }
  if (loja && !useAcesso().acessoA(loja)) return abortNavigation(createError({ statusCode: 404, message: 'Loja não encontrada', fatal: true }))
})
