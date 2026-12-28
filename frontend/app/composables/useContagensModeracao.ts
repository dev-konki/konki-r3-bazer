const chave = 'contagens-da-moderacao'
const nada: ContagensModeracao = { fila: 0, encaminhados: 0, meus: 0, atrasados: 0, conferir: 0 }

/** Os números do menu. Só busca para quem modera, e fora do painel das lojas. */
export function useContagensModeracao(buscar: () => boolean) {
  const pedir = useRequestFetch()
  return useAsyncData(chave, () => buscar() ? pedir<ContagensModeracao>('/api/moderacao/contagens') : Promise.resolve(nada), { watch: [buscar], default: () => nada })
}
export const atualizarContagens = () => refreshNuxtData(chave)
