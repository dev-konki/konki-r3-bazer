/** Quem entrou. Preenchido pelo middleware ao abrir um dos painéis. */
export const useEu = () => useState<Eu | null>('eu', () => null)

/** Toda senha é digitada no Zitadel. O tipo escolhe em qual organização de lá a pessoa entra. */
export function enderecoLogin(como: TipoConta, para?: string) {
  return `/auth/entrar?como=${como}${para ? `&para=${encodeURIComponent(para)}` : ''}`
}

/** Tela que pede o aceite dos termos e depois leva a `para`. */
export function enderecoAceite(como: TipoConta, para: string) {
  return `/aceite?como=${como}&para=${encodeURIComponent(para)}`
}

export function irParaLogin(para: string, como: TipoConta = 'lojista') {
  return navigateTo(enderecoLogin(como, para), { external: true })
}

/** Chama a API e mostra a recusa na tela. Devolve indefinido quando não deu certo, e nulo quando a resposta é vazia. */
export function useApi(como: TipoConta = 'lojista') {
  const { avisar } = useAviso()
  const rota = useRouter().currentRoute
  return async function api<T>(caminho: string, opcoes: { method?: 'POST' | 'PUT' | 'PATCH' | 'DELETE', body?: object } = {}) {
    try {
      return (await $fetch<T>(`/api${caminho}`, opcoes) ?? null) as T
    }
    catch (e) {
      const { statusCode, data } = e as { statusCode?: number, data?: { erro?: string, termos?: boolean, data?: { erro?: string } } }
      if (statusCode === 401) await irParaLogin(rota.value.fullPath, como)
      else if (data?.termos) await navigateTo(enderecoAceite(como, rota.value.fullPath))
      else avisar(data?.erro ?? data?.data?.erro ?? 'Algo deu errado. Tente de novo.')
      return undefined
    }
  }
}
